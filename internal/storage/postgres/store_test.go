package postgres

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"mini-wallet/internal/wallet"

	"github.com/jackc/pgx/v5/pgxpool"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	ctx := context.Background()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		return m.Run()
	}
	pool, err := NewPool(ctx, dsn)
	if err != nil {
		log.Fatalf("fail connect to database: %v", err)
	}
	defer pool.Close()
	err = Migrate(ctx, pool)
	if err != nil {
		err = fmt.Errorf("apply migrations: %w", err)
		log.Printf("fail to migrate table %v", err)
	}
	testPool = pool
	return m.Run()
}

func newTestStore(t *testing.T) *Store {
	t.Helper()
	ctx := context.Background()
	if testPool == nil {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	_, err := testPool.Exec(ctx, `TRUNCATE wallets RESTART IDENTITY`)
	if err != nil {
		t.Fatalf("failed to clear table %v", err)
	}
	return NewStore(testPool)
}

func TestStore_Create(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name       string
		nameWallet string
		balance    int
		wantErr    error
	}{
		{name: "успешное создание", nameWallet: "Артём", balance: 100, wantErr: nil},
		{name: "отрицательный баланс", nameWallet: "Артём", balance: -50, wantErr: wallet.ErrInvalidAmount},
		{name: "нулевой баланс", nameWallet: "Артём", balance: 0, wantErr: nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := newTestStore(t)
			created, err := store.Create(ctx, tc.nameWallet, tc.balance)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ожидали ошибку %v, получили %v", tc.wantErr, err)
			}
			if tc.wantErr == nil {
				found, err := store.Get(ctx, 1)
				if err != nil {
					t.Fatalf("не удалось получить кошелёк: %v", err)
				}
				if found != created {
					t.Fatalf("ожидали кошелек %v, получили %v", created, found)
				}
				if created.Name != tc.nameWallet {
					t.Fatalf("ожидали имя кошелька %v, получили %v", tc.nameWallet, created.Name)
				}
				if created.Balance != tc.balance || created.Id != 1 {
					t.Errorf("ожидали баланс %d и id 1, получили %+v", tc.balance, created)
				}
			}
			if tc.wantErr != nil {
				_, err := store.Get(ctx, 1)
				if !errors.Is(err, wallet.ErrNotFound) {
					t.Fatalf("ожидали кошелек %v, получили %v", wallet.ErrNotFound, err)
				}
			}
		})
	}
}

func TestStore_Get(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name    string
		id      int
		wantErr error
	}{
		{name: "успешное получение кошелька", id: 1, wantErr: nil},
		{name: "неверное id кошелька", id: 999, wantErr: wallet.ErrNotFound},
		{name: "несуществующий кошелёк", id: 0, wantErr: wallet.ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := newTestStore(t)
			created, err := store.Create(ctx, "Артём", 100)
			if err != nil {
				t.Fatalf("не удалось создать кошелёк: %v", err)
			}
			found, err := store.Get(ctx, tc.id)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ожидали ошибку %v, получили %v", tc.wantErr, err)
			}
			if tc.wantErr == nil {
				if created != found {
					t.Errorf("ожидали кошелек %v, получили %v", created, found)
				}
			}
		})
	}
}

func TestStore_Deposit(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name    string
		id      int
		amount  int
		wantErr error
	}{
		{name: "успешное пополнение кошелька", id: 1, amount: 100, wantErr: nil},
		{name: "отрицательная сумма пополнения кошелька", id: 1, amount: -100, wantErr: wallet.ErrInvalidAmount},
		{name: "нулевая сумма пополнения кошелька", id: 1, amount: 0, wantErr: wallet.ErrInvalidAmount},
		{name: "неверное id кошелька", id: 999, amount: 100, wantErr: wallet.ErrNotFound},
		{name: "пополнение несуществующего кошелька", id: 0, amount: 100, wantErr: wallet.ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := newTestStore(t)
			created, err := store.Create(ctx, "Артём", 100)
			if err != nil {
				t.Fatalf("не удалось создать кошелёк: %v", err)
			}
			deposit, err := store.Deposit(ctx, tc.id, tc.amount)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ожидали ошибку %v, получили %v", tc.wantErr, err)
			}
			found, err := store.Get(ctx, created.Id)
			if err != nil {
				t.Fatalf("не удалось получить кошелёк: %v", err)
			}
			if found.Id != created.Id {
				t.Fatalf("ожидали кошелек %v, получили %v", created.Id, found.Id)
			}
			if tc.wantErr == nil {
				if found.Balance != deposit.BalanceAfter {
					t.Errorf("получили баланс %v, ожидали %v", deposit.BalanceAfter, found.Balance)
				}
				if deposit.BalanceAfter != created.Balance+tc.amount {
					t.Errorf("получили сумму на кошельке %v, ожидали %v", deposit.BalanceAfter, created.Balance+tc.amount)
				}
				if deposit.BalanceBefore != created.Balance {
					t.Errorf("получили баланс до перевода %v, ожидали %v", deposit.BalanceBefore, created.Balance)
				}
				if deposit.WalletId != created.Id {
					t.Errorf("получили id %v, ожидали %v", deposit.WalletId, created.Id)
				}
				if deposit.Amount != tc.amount {
					t.Errorf("получили amount %v, ожидали %v", deposit.Amount, tc.amount)
				}
			} else {
				if found.Balance != created.Balance {
					t.Fatalf("получили баланс %v, ожидали %v", found.Balance, created.Balance)
				}
			}
		})
	}
}

func TestStore_Transfer(t *testing.T) {
	ctx := context.Background()
	const sum1, sum2 = 1000, 500
	tests := []struct {
		name    string
		fromID  int
		toID    int
		amount  int
		wantErr error
	}{
		{name: "успешный перевод", fromID: 1, toID: 2, amount: 100, wantErr: nil},
		{name: "перевод всей суммы", fromID: 1, toID: 2, amount: sum1, wantErr: nil},
		{name: "недостаточно средств", fromID: 1, toID: 2, amount: 2000, wantErr: wallet.ErrNotEnoughMoney},
		{name: "перевод с одинакового кошелька", fromID: 1, toID: 1, amount: 100, wantErr: wallet.ErrSameWallet},
		{name: "перевод с несуществующего кошелька", fromID: 0, toID: 1, amount: 100, wantErr: wallet.ErrNotFound},
		{name: "перевод на несуществующий кошелек", fromID: 1, toID: 0, amount: 100, wantErr: wallet.ErrNotFound},
		{name: "перевод с неправильной суммой", fromID: 1, toID: 2, amount: -100, wantErr: wallet.ErrInvalidAmount},
		{name: "перевод нулевой суммы", fromID: 1, toID: 2, amount: 0, wantErr: wallet.ErrInvalidAmount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := newTestStore(t)
			_, err1 := store.Create(ctx, "Артём", sum1)
			_, err2 := store.Create(ctx, "Кирилл", sum2)
			if err1 != nil {
				t.Fatalf("не удалось создать кошелёк: %v", err1)
			}
			if err2 != nil {
				t.Fatalf("не удалось создать кошелёк: %v", err2)
			}
			receipt, err := store.Transfer(ctx, tc.fromID, tc.toID, tc.amount)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ожидали ошибку %v, получили %v", tc.wantErr, err)
			}
			w1, err1 := store.Get(ctx, 1)
			w2, err2 := store.Get(ctx, 2)
			if err1 != nil {
				t.Fatalf("не удалось получить кошелек 1")
			}
			if err2 != nil {
				t.Fatalf("не удалось получить кошелек 2")
			}
			if tc.wantErr != nil {
				if w1.Balance != sum1 || w2.Balance != sum2 {
					t.Fatalf("ожидали баланс w1=%v, w2=%v, получили w1=%v, w2=%v", sum1, sum2, w1.Balance, w2.Balance)
				}
			}
			if tc.wantErr == nil {
				if sum1-tc.amount != w1.Balance || sum2+tc.amount != w2.Balance {
					t.Errorf("ожидали w1=%v, w2=%v, получили w1=%v, w2=%v", sum1-tc.amount, sum2+tc.amount, w1.Balance, w2.Balance)
				}
				if receipt.FromBalanceAfter != sum1-tc.amount || receipt.ToBalanceAfter != sum2+tc.amount {
					t.Errorf("неверные балансы после перевода from=%d (ожидали %d), to=%d (ожидали %d)", receipt.FromBalanceAfter, sum1-tc.amount, receipt.ToBalanceAfter, sum2+tc.amount)
				}
			}
		})
	}
}

func TestStore_ConcurrentTransfer(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	const sum = 500
	store := newTestStore(t)
	_, err1 := store.Create(ctx, "Артём", sum)
	_, err2 := store.Create(ctx, "Кирилл", sum)
	if err1 != nil {
		t.Fatalf("не удалось создать кошелёк: %v", err1)
	}
	if err2 != nil {
		t.Fatalf("не удалось создать кошелёк: %v", err2)
	}
	wg := sync.WaitGroup{}
	for i := 1; i <= 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var err error
			if i%2 == 0 {
				_, err = store.Transfer(ctx, 1, 2, 10)
			} else {
				_, err = store.Transfer(ctx, 2, 1, 10)
			}
			if err != nil {
				t.Errorf("ошибка перевода: %v", err)
			}
		}(i)
	}
	wg.Wait()
	w1, err1 := store.Get(ctx, 1)
	w2, err2 := store.Get(ctx, 2)
	if err1 != nil {
		t.Fatalf("не удалось получить кошелек 1")
	}
	if err2 != nil {
		t.Fatalf("не удалось получить кошелек 2")
	}
	if w1.Balance != sum || w2.Balance != sum {
		t.Fatalf("неверные балансы после перевода w1=%d (ожидали %d), w2=%d (ожидали %d)", w1.Balance, sum, w2.Balance, sum)
	}
}

func TestStore_ConcurrentOverdraft(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	store := newTestStore(t)
	_, err1 := store.Create(ctx, "Артём", 1000)
	_, err2 := store.Create(ctx, "Кирилл", 0)
	if err1 != nil {
		t.Fatalf("не удалось создать кошелёк: %v", err1)
	}
	if err2 != nil {
		t.Fatalf("не удалось создать кошелёк: %v", err2)
	}
	wg := sync.WaitGroup{}
	var success atomic.Int64
	var rejected atomic.Int64
	for i := 1; i <= 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := store.Transfer(ctx, 1, 2, 100)
			switch {
			case err == nil:
				success.Add(1)
			case errors.Is(err, wallet.ErrNotEnoughMoney):
				rejected.Add(1)
			default:
				t.Errorf("ошибка перевода: %v", err)
			}
		}()
	}
	wg.Wait()
	w1, err1 := store.Get(ctx, 1)
	w2, err2 := store.Get(ctx, 2)
	if err1 != nil {
		t.Fatalf("не удалось получить кошелек 1")
	}
	if err2 != nil {
		t.Fatalf("не удалось получить кошелек 2")
	}
	if w1.Balance != 0 {
		t.Errorf("ожидали баланс 0, получили: %v", w1.Balance)
	}
	if w2.Balance != 1000 {
		t.Errorf("ожидали баланс 1000, получили: %v", w2.Balance)
	}
	if success.Load() != 10 {
		t.Errorf("ожидали 10 успешных переводов, получили: %v", success.Load())
	}
	if rejected.Load() != 90 {
		t.Errorf("ожидали 90 отказов, получили: %v", rejected.Load())
	}
}

func TestStore_Delete(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name    string
		id      int
		wantErr error
	}{
		{name: "успешное удаление кошелька", id: 1, wantErr: nil},
		{name: "неверное id кошелька", id: 999, wantErr: wallet.ErrNotFound},
		{name: "несуществующий кошелёк", id: 0, wantErr: wallet.ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := newTestStore(t)
			created, err := store.Create(ctx, "Артём", 100)
			if err != nil {
				t.Fatalf("не удалось создать кошелёк: %v", err)
			}
			err = store.Delete(ctx, tc.id)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ожидали ошибку %v, получили %v", tc.wantErr, err)
			}
			err = store.Delete(ctx, tc.id)
			if !errors.Is(err, wallet.ErrNotFound) {
				t.Fatalf("ожидали ошибку %v, получили %v", wallet.ErrNotFound, err)
			}
			if tc.wantErr == nil {
				_, err = store.Get(ctx, created.Id)
				if !errors.Is(err, wallet.ErrNotFound) {
					t.Fatalf("ожидали ошибку %v, получили %v", wallet.ErrNotFound, err)
				}
			} else {
				found, err := store.Get(ctx, created.Id)
				if err != nil {
					t.Fatalf("кошелек пропал после неудачного удаления: %v", err)
				}
				if created != found {
					t.Errorf("ожидали кошелек %v, получили %v", created, found)
				}
			}
		})
	}
}

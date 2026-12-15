package wallet

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestStore_Create(t *testing.T) {
	tests := []struct {
		name       string
		nameWallet string
		balance    int
		wantErr    error
	}{
		{name: "успешное создание", nameWallet: "Артём", balance: 100, wantErr: nil},
		{name: "отрицательный баланс", nameWallet: "Артём", balance: -50, wantErr: ErrInvalidAmount},
		{name: "нулевой баланс", nameWallet: "Артём", balance: 0, wantErr: nil},
		{name: "непрвильное имя", nameWallet: "", balance: 100, wantErr: ErrNeedNameWallet},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := NewStore()
			got, err := store.Create(context.Background(), tc.nameWallet, tc.balance)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ожидали ошибку %v, получили %v", tc.wantErr, err)
			}
			if tc.wantErr == nil {
				if got.Balance != tc.balance || got.Id != 1 {
					t.Errorf("ожидали баланс %d и id 1, получили %+v", tc.balance, got)
				}
			}
		})
	}
}

func TestStore_Transfer(t *testing.T) {
	tests := []struct {
		name    string
		fromID  int
		toID    int
		amount  int
		wantErr error
	}{
		{name: "успешный перевод", fromID: 1, toID: 2, amount: 100, wantErr: nil},
		{name: "недостаточно средств", fromID: 1, toID: 2, amount: 2000, wantErr: ErrNotEnoughMoney},
		{name: "перевод с одинакового кошелька", fromID: 1, toID: 1, amount: 100, wantErr: ErrSameWallet},
		{name: "перевод с несуществующего кошелька", fromID: 1, toID: 0, amount: 100, wantErr: ErrNotFound},
		{name: "перевод с неправильной суммой", fromID: 1, toID: 2, amount: -100, wantErr: ErrInvalidAmount},
		{name: "перевод нулевой суммы", fromID: 1, toID: 2, amount: 0, wantErr: ErrInvalidAmount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := NewStore()
			_, err1 := store.Create(context.Background(), "Артём", 1000)
			_, err2 := store.Create(context.Background(), "Кирилл", 500)
			if err1 != nil {
				t.Fatalf("не удалось создать кошелёк: %v", err1)
			}
			if err2 != nil {
				t.Fatalf("не удалось создать кошелёк: %v", err2)
			}
			receipt, err := store.Transfer(context.Background(), tc.fromID, tc.toID, tc.amount)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ожидали ошибку %v, получили %v", tc.wantErr, err)
			}
			if tc.wantErr == nil {
				if receipt.FromBalanceAfter != 1000-tc.amount || receipt.ToBalanceAfter != 500+tc.amount {
					t.Errorf("неверные балансы после перевода from=%d (ожидали %d), to=%d (ожидали %d)", receipt.FromBalanceAfter, 1000-tc.amount, receipt.ToBalanceAfter, 500+tc.amount)
				}
			}
		})
	}
}

func TestStore_ConcurrentTransfer(t *testing.T) {
	store := NewStore()
	store.Create(context.Background(), "Артём", 1000)
	store.Create(context.Background(), "Кирилл", 1000)
	wg := sync.WaitGroup{}
	for i := 1; i <= 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var err error
			if i%2 == 0 {
				_, err = store.Transfer(context.Background(), 1, 2, 10)
			} else {
				_, err = store.Transfer(context.Background(), 2, 1, 10)
			}
			if err != nil {
				t.Errorf("ошибка перевода: %v", err)
			}
		}(i)
	}
	wg.Wait()
	w1, err1 := store.Get(context.Background(), 1)
	w2, err2 := store.Get(context.Background(), 2)
	if err1 != nil {
		t.Fatalf("не удалось получить кошелек 1")
	}
	if err2 != nil {
		t.Fatalf("не удалось получить кошелек 2")
	}
	if w1.Balance+w2.Balance != 2000 {
		t.Errorf("ожидали общую сумму 2000, получили %d (w1=%d, w2=%d)", w1.Balance+w2.Balance, w1.Balance, w2.Balance)
	}
}

func TestStore_ConcurrentOverdraft(t *testing.T) {
	store := NewStore()
	store.Create(context.Background(), "Артём", 1000)
	store.Create(context.Background(), "Кирилл", 0)
	wg := sync.WaitGroup{}
	var success atomic.Int64
	var rejected atomic.Int64
	for i := 1; i <= 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := store.Transfer(context.Background(), 1, 2, 100)
			switch {
			case err == nil:
				success.Add(1)
			case errors.Is(err, ErrNotEnoughMoney):
				rejected.Add(1)
			default:
				t.Errorf("ошибка перевода: %v", err)
			}
		}()
	}
	wg.Wait()
	w1, err1 := store.Get(context.Background(), 1)
	w2, err2 := store.Get(context.Background(), 2)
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

package wallet

import (
	"errors"
	"sync"
	"testing"
)

func TestStore_Create(t *testing.T) {
	tests := []struct {
		name    string
		balance int
		wantErr error
	}{
		{name: "успешное создание", balance: 100, wantErr: nil},
		{name: "отрицательный баланс", balance: -50, wantErr: ErrInvalidAmount},
		{name: "нулевой баланс", balance: 0, wantErr: nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := NewStore()
			got, err := store.Create(tc.balance)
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
			_, err1 := store.Create(1000)
			_, err2 := store.Create(500)
			if err1 != nil {
				t.Fatalf("не удалось создать кошелёк: %v", err1)
			}
			if err2 != nil {
				t.Fatalf("не удалось создать кошелёк: %v", err2)
			}
			receipt, err := store.Transfer(tc.fromID, tc.toID, tc.amount)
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
	store.Create(1000)
	store.Create(1000)
	wg := sync.WaitGroup{}
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var err error
			if i%2 == 0 {
				_, err = store.Transfer(1, 2, 10)
			} else {
				_, err = store.Transfer(2, 1, 10)
			}
			if err != nil {
				t.Errorf("ошибка перевода: %v", err)
			}
		}(i)
		wg.Wait()
		w1, _ := store.Get(1)
		w2, _ := store.Get(2)
		if w1.Balance+w2.Balance != 2000 {
			t.Errorf("ожидали общую сумму 2000, получили %d (w1=%d, w2=%d)", w1.Balance+w2.Balance, w1.Balance, w2.Balance)
		}
	}
}

package wallet

import (
	"context"
	"sync"
	"time"
)

type Wallet struct {
	Id      int    `json:"id"`
	Name    string `json:"name"`
	Balance int    `json:"balance"`
}

type Store struct {
	mtx     sync.RWMutex
	wallets map[int]*Wallet
	nextID  int
}

func NewStore() *Store {
	return &Store{wallets: make(map[int]*Wallet), nextID: 1}
}

func (s *Store) Get(ctx context.Context, id int) (Wallet, error) {
	s.mtx.RLock()
	defer s.mtx.RUnlock()
	w, ok := s.wallets[id]
	if !ok {
		return Wallet{}, ErrNotFound
	}
	return *w, nil
}

func (s *Store) Create(ctx context.Context, name string, balance int) (Wallet, error) {
	if balance < 0 {
		return Wallet{}, ErrInvalidAmount
	}
	if name == "" {
		return Wallet{}, ErrNeedNameWallet
	}
	s.mtx.Lock()
	defer s.mtx.Unlock()
	newWallet := Wallet{Id: s.nextID, Name: name, Balance: balance}
	s.wallets[s.nextID] = &newWallet
	s.nextID++
	return newWallet, nil
}

func (s *Store) Deposit(ctx context.Context, id, amount int) (DepositReceipt, error) {
	if amount <= 0 {
		return DepositReceipt{}, ErrInvalidAmount
	}
	s.mtx.Lock()
	defer s.mtx.Unlock()
	w, ok := s.wallets[id]
	if !ok {
		return DepositReceipt{}, ErrNotFound
	}
	balBefore := w.Balance
	w.Balance += amount
	return DepositReceipt{
		CreatedAt:     time.Now().UTC(),
		WalletId:      id,
		Amount:        amount,
		BalanceBefore: balBefore,
		BalanceAfter:  w.Balance,
	}, nil
}

func (s *Store) Transfer(ctx context.Context, fromId, toId, amount int) (TransferReceipt, error) {
	if amount <= 0 {
		return TransferReceipt{}, ErrInvalidAmount
	}
	if fromId == toId {
		return TransferReceipt{}, ErrSameWallet
	}
	s.mtx.Lock()
	defer s.mtx.Unlock()
	valFrom, okFrom := s.wallets[fromId]
	if !okFrom {
		return TransferReceipt{}, ErrNotFound
	}
	valTo, okTo := s.wallets[toId]
	if !okTo {
		return TransferReceipt{}, ErrNotFound
	}
	if valFrom.Balance-amount < 0 {
		return TransferReceipt{}, ErrNotEnoughMoney
	}
	fromBefore := valFrom.Balance
	toBefore := valTo.Balance
	valFrom.Balance -= amount
	valTo.Balance += amount

	return TransferReceipt{
		CreatedAt:         time.Now().UTC(),
		FromID:            fromId,
		ToID:              toId,
		Amount:            amount,
		FromBalanceBefore: fromBefore,
		FromBalanceAfter:  valFrom.Balance,
		ToBalanceBefore:   toBefore,
		ToBalanceAfter:    valTo.Balance,
	}, nil
}

func (s *Store) Delete(ctx context.Context, id int) error {
	s.mtx.Lock()
	defer s.mtx.Unlock()
	_, ok := s.wallets[id]
	if !ok {
		return ErrNotFound
	}
	delete(s.wallets, id)
	return nil
}

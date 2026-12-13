package postgres

import (
	"context"
	"errors"
	"time"

	"mini-wallet/internal/wallet"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Get(ctx context.Context, id int) (wallet.Wallet, error) {
	var w wallet.Wallet
	err := s.pool.QueryRow(ctx,
		`SELECT id, name, balance FROM wallets WHERE id = $1;`,
		id,
	).Scan(&w.Id, &w.Name, &w.Balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return wallet.Wallet{}, wallet.ErrNotFound
	}
	if err != nil {
		return wallet.Wallet{}, err
	}
	return w, nil
}

func (s *Store) Create(ctx context.Context, name string, balance int) (wallet.Wallet, error) {
	if name == "" {
		return wallet.Wallet{}, wallet.ErrNeedNameWallet
	}
	if balance < 0 {
		return wallet.Wallet{}, wallet.ErrInvalidAmount
	}
	var w wallet.Wallet
	err := s.pool.QueryRow(ctx,
		`INSERT INTO wallets (name, balance) VALUES ($1, $2) RETURNING id, name, balance;`,
		name, balance,
	).Scan(&w.Id, &w.Name, &w.Balance)
	if err != nil {
		return wallet.Wallet{}, err
	}
	return w, nil
}

func (s *Store) Deposit(ctx context.Context, id, amount int) (wallet.DepositReceipt, error) {
	if amount <= 0 {
		return wallet.DepositReceipt{}, wallet.ErrInvalidAmount
	}
	var after int
	err := s.pool.QueryRow(ctx,
		`UPDATE wallets SET balance = balance + $2 WHERE id = $1 RETURNING balance`,
		id, amount,
	).Scan(&after)
	if errors.Is(err, pgx.ErrNoRows) {
		return wallet.DepositReceipt{}, wallet.ErrNotFound
	}
	if err != nil {
		return wallet.DepositReceipt{}, err
	}
	before := after - amount
	return wallet.DepositReceipt{
		CreatedAt:     time.Now().UTC(),
		WalletId:      id,
		Amount:        amount,
		BalanceBefore: before,
		BalanceAfter:  after,
	}, nil
}

func (s *Store) lockBalance(ctx context.Context, tx pgx.Tx, id int) (int, error) {
	var c int
	err := tx.QueryRow(ctx, `SELECT balance FROM wallets WHERE id = $1 FOR UPDATE`, id).Scan(&c)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, wallet.ErrNotFound
	}
	return c, err
}

func (s *Store) Transfer(ctx context.Context, fromId, toId, amount int) (wallet.TransferReceipt, error) {
	if amount <= 0 {
		return wallet.TransferReceipt{}, wallet.ErrInvalidAmount
	}
	if fromId == toId {
		return wallet.TransferReceipt{}, wallet.ErrSameWallet
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return wallet.TransferReceipt{}, err
	}
	defer tx.Rollback(ctx)
	first, second := fromId, toId
	if first > second {
		first, second = second, first
	}
	balFirst, err := s.lockBalance(ctx, tx, first)
	if err != nil {
		return wallet.TransferReceipt{}, err
	}
	balSecond, err := s.lockBalance(ctx, tx, second)
	if err != nil {
		return wallet.TransferReceipt{}, err
	}
	var fromBalance, toBalance int
	if fromId < toId {
		fromBalance, toBalance = balFirst, balSecond
	} else {
		toBalance, fromBalance = balFirst, balSecond
	}
	fromBalanceAfter := fromBalance - amount
	toBalanceAfter := toBalance + amount
	if fromBalance < amount {
		return wallet.TransferReceipt{}, wallet.ErrNotEnoughMoney
	}
	_, err = tx.Exec(ctx, `UPDATE wallets SET balance = $1 WHERE id = $2`, fromBalanceAfter, fromId)
	if err != nil {
		return wallet.TransferReceipt{}, err
	}
	_, err = tx.Exec(ctx, `UPDATE wallets SET balance = $1 WHERE id = $2`, toBalanceAfter, toId)
	if err != nil {
		return wallet.TransferReceipt{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return wallet.TransferReceipt{}, nil
	}
	if err != nil {
		return wallet.TransferReceipt{}, nil
	}
	return wallet.TransferReceipt{
		CreatedAt:         time.Now().UTC(),
		FromID:            fromId,
		ToID:              toId,
		Amount:            amount,
		FromBalanceBefore: fromBalance,
		FromBalanceAfter:  fromBalanceAfter,
		ToBalanceBefore:   toBalance,
		ToBalanceAfter:    toBalanceAfter,
	}, nil
}

func (s *Store) Delete(ctx context.Context, id int) error {
	del, err := s.pool.Exec(ctx, `DELETE FROM wallets WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if del.RowsAffected() == 0 {
		return wallet.ErrNotFound
	}
	return nil
}

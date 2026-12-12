package wallet

import "errors"

var (
	ErrNotFound       = errors.New("wallet not found")
	ErrInvalidAmount  = errors.New("balance must be positive")
	ErrSameWallet     = errors.New("cannot transfer to the same wallet")
	ErrNotEnoughMoney = errors.New("not enough money")
	ErrNeedNameWallet = errors.New("need name of wallet")
)

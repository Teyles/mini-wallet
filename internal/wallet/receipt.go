package wallet

import "time"

type DepositReceipt struct {
	CreatedAt     time.Time `json:"created_at"`
	WalletId      int       `json:"wallet_id"`
	Amount        int       `json:"amount"`
	BalanceBefore int       `json:"balance_before"`
	BalanceAfter  int       `json:"balance_after"`
}

type TransferReceipt struct {
	CreatedAt         time.Time `json:"created_at"`
	FromID            int       `json:"from_id"`
	ToID              int       `json:"to_id"`
	Amount            int       `json:"amount"`
	FromBalanceBefore int       `json:"from_balance_before"`
	FromBalanceAfter  int       `json:"from_balance_after"`
	ToBalanceBefore   int       `json:"to_balance_before"`
	ToBalanceAfter    int       `json:"to_balance_after"`
}

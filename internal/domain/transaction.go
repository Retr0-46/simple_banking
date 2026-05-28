package domain

import "time"

type TransactionType string

const (
	TransactionDeposit  TransactionType = "deposit"
	TransactionWithdraw TransactionType = "withdraw"
	TransactionTransfer TransactionType = "transfer"
)

type Transaction struct {
	ID        string
	FromID    string
	ToID      string
	Amount    int64
	Type      TransactionType
	CreatedAt time.Time
}

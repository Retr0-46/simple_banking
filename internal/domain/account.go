package domain

type Account struct {
	ID      string
	UserID  string
	Balance int64
}

func NewAccount(id string, userID string) Account {
	return Account{
		ID:      id,
		UserID:  userID,
		Balance: 0,
	}
}

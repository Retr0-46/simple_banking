package storage

import (
	"errors"
	"simple_banking/internal/domain"
)

var ErrUserNotFound = errors.New("User Not Found")
var ErrAccountNotFound = errors.New("Account Not Found")

type MemoryStorage struct {
	users        map[string]domain.User
	accounts     map[string]domain.Account
	transactions []domain.Transaction
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		users:        make(map[string]domain.User),
		accounts:     make(map[string]domain.Account),
		transactions: make([]domain.Transaction, 0),
	}
}

func (s *MemoryStorage) GetUser(id string) (domain.User, error) {
	user, ok := s.users[id]
	if !ok {
		return domain.User{}, ErrUserNotFound
	}

	return user, nil
}

func (s *MemoryStorage) SaveUser(user domain.User) {
	s.users[user.ID] = user
}

func (s *MemoryStorage) SaveAccount(account domain.Account) {
	s.accounts[account.ID] = account
}

func (s *MemoryStorage) GetAccount(id string) (domain.Account, error) {
	account, ok := s.accounts[id]
	if !ok {
		return domain.Account{}, ErrAccountNotFound
	}
	return account, nil
}

func (s *MemoryStorage) UpdateAccount(account domain.Account) error {
	_, ok := s.accounts[account.ID]
	if !ok {
		return ErrAccountNotFound
	}

	s.accounts[account.ID] = account
	return nil
}

func (s *MemoryStorage) SaveTransaction(transaction domain.Transaction) {
	s.transactions = append(s.transactions, transaction)
}

func (s *MemoryStorage) Transactions() []domain.Transaction {
	return append([]domain.Transaction(nil), s.transactions...)
}

package service

import (
	"errors"
	"fmt"
	"time"

	"simple_banking/internal/domain"
)

var ErrInvalidAmount = errors.New("amount must be positive")
var ErrInsufficientFunds = errors.New("insufficient funds")
var ErrSameAccountTransfer = errors.New("cannot transfer to the same account")

type BankingService struct {
	storage Storage
}

type Storage interface {
	SaveUser(user domain.User)
	GetUser(id string) (domain.User, error)

	SaveAccount(account domain.Account)
	GetAccount(id string) (domain.Account, error)
	UpdateAccount(account domain.Account) error

	SaveTransaction(transaction domain.Transaction)
	Transactions() []domain.Transaction
}

func NewBankingService(storage Storage) *BankingService {
	return &BankingService{
		storage: storage,
	}
}

func (s *BankingService) CreateUser(id string, name string) domain.User {
	user := domain.NewUser(id, name)

	s.storage.SaveUser(user)
	return user
}

func (s *BankingService) OpenAccount(id string, userID string) (domain.Account, error) {
	_, err := s.storage.GetUser(userID)
	if err != nil {
		return domain.Account{}, err
	}

	account := domain.NewAccount(id, userID)
	s.storage.SaveAccount(account)
	return account, nil
}

func (s *BankingService) Transfer(fromID string, toID string, amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	if fromID == toID {
		return ErrSameAccountTransfer
	}

	fromAccount, err := s.storage.GetAccount(fromID)
	if err != nil {
		return err
	}

	toAccount, err := s.storage.GetAccount(toID)
	if err != nil {
		return err
	}

	if fromAccount.Balance < amount {
		return ErrInsufficientFunds
	}

	fromAccount.Balance -= amount
	toAccount.Balance += amount

	err = s.storage.UpdateAccount(toAccount)
	if err != nil {
		return err
	}

	err = s.storage.UpdateAccount(fromAccount)
	if err != nil {
		return err
	}

	transaction := domain.Transaction{
		ID:        newTransactionID(),
		FromID:    fromID,
		ToID:      toID,
		Amount:    amount,
		Type:      domain.TransactionTransfer,
		CreatedAt: time.Now(),
	}

	s.storage.SaveTransaction(transaction)

	return nil
}

func newTransactionID() string {
	return fmt.Sprintf("tx_%d", time.Now().UnixNano())
}

func (s *BankingService) GetAccount(id string) (domain.Account, error) {
	return s.storage.GetAccount(id)
}

func (s *BankingService) Transactions() []domain.Transaction {
	return s.storage.Transactions()
}

func (s *BankingService) Deposit(accountID string, amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	account, err := s.storage.GetAccount(accountID)
	if err != nil {
		return err
	}

	account.Balance += amount

	err = s.storage.UpdateAccount(account)
	if err != nil {
		return err
	}

	transaction := domain.Transaction{
		ID:        newTransactionID(),
		FromID:    accountID,
		ToID:      accountID,
		Amount:    amount,
		Type:      domain.TransactionDeposit,
		CreatedAt: time.Now(),
	}

	s.storage.SaveTransaction(transaction)
	return nil
}

func (s *BankingService) Withdraw(accountID string, amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	account, err := s.storage.GetAccount(accountID)
	if err != nil {
		return err
	}

	if account.Balance < amount {
		return ErrInsufficientFunds
	}

	account.Balance -= amount
	err = s.storage.UpdateAccount(account)
	if err != nil {
		return err
	}

	transaction := domain.Transaction{
		ID:        newTransactionID(),
		FromID:    accountID,
		ToID:      accountID,
		Amount:    amount,
		Type:      domain.TransactionWithdraw,
		CreatedAt: time.Now(),
	}
	s.storage.SaveTransaction(transaction)

	return nil
}

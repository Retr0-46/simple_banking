package service

import (
	"simple_banking/internal/storage"
	"testing"
)

func newTestBank() *BankingService {
	store := storage.NewMemoryStorage()
	return NewBankingService(store)
}

func TestDepositIncreasesBalance(t *testing.T) {
	store := storage.NewMemoryStorage()
	bank := NewBankingService(store)

	user := bank.CreateUser("user_1", "alex")

	account, err := bank.OpenAccount("acc_1", user.ID)
	if err != nil {
		t.Fatal(err)
	}

	err = bank.Deposit(account.ID, 10000)
	if err != nil {
		t.Fatal(err)
	}

	updatedAccount, err := bank.GetAccount(account.ID)
	if err != nil {
		t.Fatal(err)
	}

	if updatedAccount.Balance != 10000 {
		t.Fatalf("expected balance %d, got %d", 10000, updatedAccount.Balance)
	}
}

func TestDepositRejectsInvalidAmount(t *testing.T) {
	bank := newTestBank()

	user := bank.CreateUser("user_1", "Alex")

	account, err := bank.OpenAccount("acc_1", user.ID)
	if err != nil {
		t.Fatal(err)
	}

	err = bank.Deposit(account.ID, 0)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err != ErrInvalidAmount {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}
}

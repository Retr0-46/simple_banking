package storage

import (
	"simple_banking/internal/domain"
	"testing"
)

func TestMemory(t *testing.T) {
	store := NewMemoryStorage()

	user := domain.NewUser("test_1", "test")

	store.SaveUser(user)
	user, err := store.GetUser("test_1")
	if err != nil {
		t.Fatal(err)
	}
	account := domain.NewAccount("test_11", "test_1")
	store.SaveAccount(account)

	account, err = store.GetAccount("test_11")
	if err != nil {
		t.Fatal(err)
	}

	_, err = store.GetUser("unknown")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

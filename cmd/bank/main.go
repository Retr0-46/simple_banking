package main

import (
	"log"
	"simple_banking/internal/service"
	"simple_banking/internal/storage"

	"encoding/json"
	"net/http"
)

func main() {
	store := storage.NewMemoryStorage()
	bank := service.NewBankingService(store)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /users", createUserHandler(bank))
	mux.HandleFunc("POST /accounts", createAccountHandler(bank))
	mux.HandleFunc("POST /deposit", depositHandler(bank))
	mux.HandleFunc("POST /transfer", transferHandler(bank))
	mux.HandleFunc("POST /withdraw", withdrawHandler(bank))
	mux.HandleFunc("GET /transactions", transactionsHandler(bank))

	log.Println("Server stagted on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))

}

func writerJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		log.Println(err)
	}
}

func createUserHandler(bank *service.BankingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		user := bank.CreateUser(req.ID, req.Name)

		writerJSON(w, http.StatusCreated, user)
	}
}

func createAccountHandler(bank *service.BankingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			ID     string `json:"id"`
			UserID string `json:"user_id"`
		}

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		account, err := bank.OpenAccount(req.ID, req.UserID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		writerJSON(w, http.StatusCreated, account)
	}
}

func depositHandler(bank *service.BankingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			AccountID string `json:"account_id"`
			Amount    int64  `json:"amount"`
		}

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		err = bank.Deposit(req.AccountID, int64(req.Amount))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		writerJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func withdrawHandler(bank *service.BankingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			AccountID string `json:"account_id"`
			Amount    int64  `json:"amount"`
		}

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		err = bank.Withdraw(req.AccountID, req.Amount)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		writerJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func transferHandler(bank *service.BankingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "invalid method", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			FromID string `json:"from_id"`
			ToID   string `json:"to_id"`
			Amount int64  `json:"amount"`
		}

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		err = bank.Transfer(req.FromID, req.ToID, req.Amount)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		writerJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func transactionsHandler(bank *service.BankingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		transactions := bank.Transactions()
		writerJSON(w, http.StatusOK, transactions)
	}
}

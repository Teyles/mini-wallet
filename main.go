package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
)

var (
	wallets map[int]*Wallet
	mtx     sync.RWMutex
)

type TransferRequest struct {
	FromId int `json:"from_id"`
	ToId   int `json:"to_id"`
	Amount int `json:"amount"`
}

type Amount struct {
	Amount int `json:"amount"`
}

type Wallet struct {
	Id      int `json:"id"`
	Balance int `json:"balance"`
}

func createWalletHandler(w http.ResponseWriter, r *http.Request) {
	var newWallet Wallet
	err := json.NewDecoder(r.Body).Decode(&newWallet)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if newWallet.Balance <= 0 {
		http.Error(w, "balance must be positive", http.StatusBadRequest)
		return
	}

	mtx.Lock()
	newWallet.Id = len(wallets) + 1
	wallets[newWallet.Id] = &newWallet
	mtx.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newWallet)
}

func depositHandler(w http.ResponseWriter, r *http.Request) {
	idWallet := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idWallet)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	var depositRequest Amount
	err = json.NewDecoder(r.Body).Decode(&depositRequest)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if depositRequest.Amount <= 0 {
		http.Error(w, "bad sum", http.StatusBadRequest)
		return
	}
	mtx.Lock()
	defer mtx.Unlock()
	val, ok := wallets[id]
	if !ok {
		http.Error(w, "wallet not found", http.StatusNotFound)
		return
	}

	val.Balance += depositRequest.Amount
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(val)
}

func TransferRequestHandler(w http.ResponseWriter, r *http.Request) {
	var TransferRequest TransferRequest
	err := json.NewDecoder(r.Body).Decode(&TransferRequest)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if TransferRequest.Amount <= 0 || TransferRequest.FromId == TransferRequest.ToId {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	mtx.Lock()
	defer mtx.Unlock()
	valFrom, okFrom := wallets[TransferRequest.FromId]
	if !okFrom {
		http.Error(w, "wallet not found", http.StatusNotFound)
		return
	}
	valTo, okTo := wallets[TransferRequest.ToId]
	if !okTo {
		http.Error(w, "wallet not found", http.StatusNotFound)
		return
	}
	if valFrom.Balance-TransferRequest.Amount < 0 {
		http.Error(w, "not enough money", http.StatusUnprocessableEntity)
		return
	}
	valFrom.Balance -= TransferRequest.Amount
	valTo.Balance += TransferRequest.Amount
	data := map[string]string{"status": "ok"}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func walletHandler(w http.ResponseWriter, r *http.Request) {
	idWallet := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idWallet)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}

	mtx.RLock()
	val, ok := wallets[id]
	mtx.RUnlock()

	if !ok {
		http.Error(w, "wallet not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(val)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]string{"status": "ok"}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func main() {
	wallets = map[int]*Wallet{
		1: {Id: 1, Balance: 50},
		2: {Id: 2, Balance: 100},
		3: {Id: 3, Balance: 200},
	}

	http.HandleFunc("GET /health", healthHandler)
	http.HandleFunc("GET /wallet", walletHandler)
	http.HandleFunc("POST /wallet", createWalletHandler)
	http.HandleFunc("POST /wallet/deposit", depositHandler)
	http.HandleFunc("POST /wallet/transfer", TransferRequestHandler)

	fmt.Println("Запускаю HTTP сервер!")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("failed to start HTTP server:", err)
	}
}

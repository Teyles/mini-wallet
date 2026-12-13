package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"mini-wallet/internal/wallet"
)

type API struct {
	store WalletStore
}

type createWalletRequest struct {
	Name    string `json:"name"`
	Balance int    `json:"balance"`
}

type depositWalletRequest struct {
	Amount int `json:"amount"`
}

type transferRequest struct {
	FromId int `json:"from_id"`
	ToId   int `json:"to_id"`
	Amount int `json:"amount"`
}

type WalletStore interface {
	Get(ctx context.Context, id int) (wallet.Wallet, error)
	Create(ctx context.Context, name string, balance int) (wallet.Wallet, error)
	Deposit(ctx context.Context, id, amount int) (wallet.DepositReceipt, error)
	Transfer(ctx context.Context, fromId, toId, amount int) (wallet.TransferReceipt, error)
	Delete(ctx context.Context, id int) error
}

const maxBodyBytes = 1 << 20

func NewAPI(store WalletStore) *API {
	return &API{store: store}
}

func (a *API) GetWallet(w http.ResponseWriter, r *http.Request) {
	idWallet := r.PathValue("id")
	id, err := strconv.Atoi(idWallet)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	foundWallet, err := a.store.Get(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, wallet.ErrNotFound):
			http.Error(w, "wallet not found", http.StatusNotFound)
			return
		default:
			log.Printf("server error: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(foundWallet)
}

func (a *API) CreateWallet(w http.ResponseWriter, r *http.Request) {
	var newWallet createWalletRequest
	if !decodeJSON(w, r, &newWallet) {
		return
	}
	createdWallet, err := a.store.Create(r.Context(), newWallet.Name, newWallet.Balance)
	if errors.Is(err, wallet.ErrInvalidAmount) {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if err != nil {
		log.Printf("server error: %v", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdWallet)
}

func (a *API) DepositWallet(w http.ResponseWriter, r *http.Request) {
	var depositRequest depositWalletRequest
	idWallet := r.PathValue("id")
	id, err := strconv.Atoi(idWallet)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if !decodeJSON(w, r, &depositRequest) {
		return
	}
	receipt, err := a.store.Deposit(r.Context(), id, depositRequest.Amount)
	if err != nil {
		switch {
		case errors.Is(err, wallet.ErrNotFound):
			http.Error(w, "wallet not found", http.StatusNotFound)
			return
		case errors.Is(err, wallet.ErrInvalidAmount):
			http.Error(w, "amount must be positive", http.StatusBadRequest)
			return
		default:
			log.Printf("server error: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(receipt)
}

func (a *API) TransferWallet(w http.ResponseWriter, r *http.Request) {
	var transferReq transferRequest
	if !decodeJSON(w, r, &transferReq) {
		return
	}
	receipt, err := a.store.Transfer(r.Context(), transferReq.FromId, transferReq.ToId, transferReq.Amount)
	if err != nil {
		switch {
		case errors.Is(err, wallet.ErrNotFound):
			http.Error(w, "wallet not found", http.StatusNotFound)
			return
		case errors.Is(err, wallet.ErrSameWallet):
			http.Error(w, "cannot transfer to the same wallet", http.StatusBadRequest)
			return
		case errors.Is(err, wallet.ErrInvalidAmount):
			http.Error(w, "amount must be positive", http.StatusBadRequest)
			return
		case errors.Is(err, wallet.ErrNotEnoughMoney):
			http.Error(w, "not enough money", http.StatusUnprocessableEntity)
			return
		default:
			log.Printf("server error: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(receipt)
}

func (a *API) DeleteWallet(w http.ResponseWriter, r *http.Request) {
	idWallet := r.PathValue("id")
	id, err := strconv.Atoi(idWallet)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	err = a.store.Delete(r.Context(), id)
	if err != nil {
		if errors.Is(err, wallet.ErrNotFound) {
			http.Error(w, "wallet not found", http.StatusNotFound)
			return
		} else {
			log.Printf("server error: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

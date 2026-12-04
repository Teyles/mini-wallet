package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"mini-wallet/internal/wallet"
)

type Api struct {
	store *wallet.Store
}

type createWalletRequest struct {
	Balance int `json:"balance"`
}

type depositWalletRequest struct {
	Id     int `json:"id"`
	Amount int `json:"amount"`
}

type transferRequest struct {
	FromId int `json:"from_id"`
	ToId   int `json:"to_id"`
	Amount int `json:"amount"`
}

func NewApi(store *wallet.Store) *Api {
	return &Api{store: store}
}

func (a *Api) GetWallet(w http.ResponseWriter, r *http.Request) {
	idWallet := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idWallet)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	foundWallet, err := a.store.Get(id)
	if err != nil {
		http.Error(w, "wallet not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(foundWallet)
}

func (a *Api) CreateWallet(w http.ResponseWriter, r *http.Request) {
	var newWallet createWalletRequest
	defer r.Body.Close()
	err := json.NewDecoder(r.Body).Decode(&newWallet)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return

	}
	createdWallet, err := a.store.Create(newWallet.Balance)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdWallet)
}

func (a *Api) DepositWallet(w http.ResponseWriter, r *http.Request) {
	var depositRequest depositWalletRequest
	err := json.NewDecoder(r.Body).Decode(&depositRequest)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	receipt, err := a.store.Deposit(depositRequest.Id, depositRequest.Amount)
	if err != nil {
		switch {
		case errors.Is(err, wallet.ErrNotFound):
			http.Error(w, "wallet not found", http.StatusNotFound)
			return
		case errors.Is(err, wallet.ErrInvalidAmount):
			http.Error(w, "amount must be positive", http.StatusBadRequest)
			return
		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(receipt)
}

func (a *Api) TransferRequestWallet(w http.ResponseWriter, r *http.Request) {
	var transferReq transferRequest
	err := json.NewDecoder(r.Body).Decode(&transferReq)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	receipt, err := a.store.Transfer(transferReq.FromId, transferReq.ToId, transferReq.Amount)
	if err != nil {
		switch {
		case errors.Is(err, wallet.ErrNotFound):
			http.Error(w, "wallet not found", http.StatusNotFound)
			return
		case errors.Is(err, wallet.ErrSameWallet):
			http.Error(w, "cannot transfer to the same wallet", http.StatusBadRequest)
		case errors.Is(err, wallet.ErrInvalidAmount):
			http.Error(w, "amount must be positive", http.StatusBadRequest)
			return
		case errors.Is(err, wallet.ErrNotEnoughMoney):
			http.Error(w, "not enough money", http.StatusBadRequest)
		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(receipt)
}

func (a *Api) DeleteWallet(w http.ResponseWriter, r *http.Request) {
	idWallet := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idWallet)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	err = a.store.Delete(id)
	if err != nil {
		if errors.Is(err, wallet.ErrNotFound) {
			http.Error(w, "wallet not found", http.StatusNotFound)
			return
		} else {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

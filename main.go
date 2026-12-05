package main

import (
	"log"
	"net/http"
	"time"

	"mini-wallet/internal/httpapi"
	"mini-wallet/internal/wallet"
)

func main() {
	store := wallet.NewStore()
	api := httpapi.NewAPI(store)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /wallet", api.GetWallet)
	mux.HandleFunc("POST /wallet", api.CreateWallet)
	mux.HandleFunc("POST /wallet/deposit", api.DepositWallet)
	mux.HandleFunc("POST /wallet/transfer", api.TransferWallet)
	mux.HandleFunc("DELETE /wallet", api.DeleteWallet)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Println("Запускаю HTTP сервер!")
	err := srv.ListenAndServe()
	if err != nil {
		log.Fatalf("failed to start HTTP server: %v", err)
	}
}

package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mini-wallet/feature_postgres"
	"mini-wallet/internal/httpapi"
	"mini-wallet/internal/wallet"
)

func main() {
	store := wallet.NewStore()
	api := httpapi.NewAPI(store)
	mux := http.NewServeMux()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	featurepostgres.CheckConnect()

	mux.HandleFunc("GET /wallet/{id}", api.GetWallet)
	mux.HandleFunc("POST /wallet", api.CreateWallet)
	mux.HandleFunc("POST /wallet/{id}/deposit", api.DepositWallet)
	mux.HandleFunc("POST /wallet/transfer", api.TransferWallet)
	mux.HandleFunc("DELETE /wallet/{id}", api.DeleteWallet)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Println("Запускаю HTTP сервер!")
	go func() {
		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("получил сигнал о завершении HTTP сервера, выхожу")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := srv.Shutdown(shutdownCtx)
	if err != nil {
		log.Printf("shutdown error: %v", err)
	}
	log.Println("сервер остановлен")
}

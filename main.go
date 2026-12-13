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

	"mini-wallet/internal/httpapi"
	"mini-wallet/internal/storage/postgres"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	mux := http.NewServeMux()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("no password set")
	}
	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		log.Fatalf("fail create connect to database: %v", err)
	}
	err = postgres.Migrate(ctx, pool)
	if err != nil {
		log.Fatalf("fail migrate to database: %v", err)
	}
	defer pool.Close()
	store := postgres.NewStore(pool)
	api := httpapi.NewAPI(store)

	log.Println("succeed connection to database")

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

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	log.Println("сервер остановлен")
}

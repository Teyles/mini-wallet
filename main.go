package main

import (
	"fmt"
	"net/http"

	"mini-wallet/internal/httpapi"
	"mini-wallet/internal/wallet"
)

func main() {
	store := wallet.NewStore()
	api := httpapi.NewApi(store)

	http.HandleFunc("GET /wallet", api.GetWallet)
	http.HandleFunc("POST /wallet", api.CreateWallet)
	http.HandleFunc("POST /wallet/deposit", api.DepositWallet)
	http.HandleFunc("POST /wallet/transfer", api.TransferRequestWallet)
	http.HandleFunc("DELETE /wallet", api.DeleteWallet)

	fmt.Println("Запускаю HTTP сервер!")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("failed to start HTTP server:", err)
	}
}
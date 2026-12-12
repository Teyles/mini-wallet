package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mini-wallet/internal/wallet"
)

func TestAPI_CreateWallet(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{name: "успешное создание", body: `{"name": "Артём", "balance": 500}`, wantStatus: http.StatusCreated},
		{name: "битый JSON", body: `{"name": "Артём", "balance": "много"}`, wantStatus: http.StatusBadRequest},
		{name: "отрицательный баланс", body: `{"name": "Артём", "balance": -100}`, wantStatus: http.StatusBadRequest},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := wallet.NewStore()
			api := NewAPI(store)
			req := httptest.NewRequest(http.MethodPost, "/wallet", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			api.CreateWallet(rec, req)
			if rec.Code != tc.wantStatus {
				t.Errorf("ожидали статус %d, получили %d", tc.wantStatus, rec.Code)
			}
		})
	}
}

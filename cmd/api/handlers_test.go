package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lozayonasadugna-dotcom/addis-eats-api-capstone-project/internal/menu"
	"github.com/lozayonasadugna-dotcom/addis-eats-api-capstone-project/internal/order"
)

func newTestApp(t *testing.T) *application {
	t.Helper()
	dishStore := menu.NewMemoryStore()
	if err := menu.Seed(t.Context(), dishStore); err != nil {
		t.Fatalf("seed dishes: %v", err)
	}
	return &application{
		addr:          ":0",
		allowedOrigin: "*",
		logger:        slog.New(slog.NewJSONHandler(io.Discard, nil)),
		dishes:        dishStore,
		orders:        order.NewMemoryStore(),
	}
}

func TestOrderLifecycleAndOwnership404(t *testing.T) {
	app := newTestApp(t)
	h := app.routes()

	body := bytes.NewBufferString(`{"area":"Bole","items":[{"dish_id":"d2","quantity":2}]}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/orders", body)
	req.Header.Set("Authorization", "Bearer customer:u1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("create order status = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}

	var created struct {
		Data order.Order `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created order: %v", err)
	}

	// Cross-user read must return 404 (not 403).
	reqOther := httptest.NewRequest(http.MethodGet, "/v1/orders/"+created.Data.ID, nil)
	reqOther.Header.Set("Authorization", "Bearer customer:u2")
	recOther := httptest.NewRecorder()
	h.ServeHTTP(recOther, reqOther)
	if recOther.Code != http.StatusNotFound {
		t.Fatalf("cross-user GET status = %d, want 404", recOther.Code)
	}

	// Illegal transition must return 422.
	reqBad := httptest.NewRequest(http.MethodPatch, "/v1/orders/"+created.Data.ID, bytes.NewBufferString(`{"status":"delivered"}`))
	reqBad.Header.Set("Authorization", "Bearer customer:u1")
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusUnprocessableEntity {
		t.Fatalf("illegal transition status = %d, want 422", recBad.Code)
	}
}

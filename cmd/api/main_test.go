package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/arthurschuelter/plutus/cmd/api/cache"
	"github.com/arthurschuelter/plutus/internal/portfolio"
)

func TestHandleAssets(t *testing.T) {
	assets := []portfolio.Asset{
		{Symbol: "PETR4", Label: "Petrobras", Quantity: 10, TotalCost: 100, AverageCost: 10, Class: portfolio.ClassStock},
		{Symbol: "HGLG11", Label: "CSHG Logística", Quantity: 5, TotalCost: 500, AverageCost: 100, Class: portfolio.ClassFII},
	}

	req := httptest.NewRequest(http.MethodGet, "/assets", nil)
	rec := httptest.NewRecorder()

	HandleAssets(assets)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var got AssetsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got.Assets) != len(assets) {
		t.Fatalf("got %d assets, want %d", len(got.Assets), len(assets))
	}
	for i := range assets {
		if got.Assets[i] != assets[i] {
			t.Errorf("asset %d = %+v, want %+v", i, got.Assets[i], assets[i])
		}
	}
}

func TestRoutes(t *testing.T) {
	symbols := []cache.Symbol{{Name: "PETR4", Price: 12}}
	assets := []portfolio.Asset{{Symbol: "PETR4", Quantity: 10, Class: portfolio.ClassStock}}
	mux := newMux(symbols, assets)

	for _, tc := range []struct {
		path string
		want int
	}{
		{"/assets", http.StatusOK},
		{"/symbols", http.StatusOK},
		{"/unknown", http.StatusNotFound},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != tc.want {
			t.Errorf("GET %s status = %d, want %d", tc.path, rec.Code, tc.want)
		}
	}
}

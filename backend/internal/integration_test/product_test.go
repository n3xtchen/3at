package test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/n3xtchen/gin-3at/internal/dto"
)

func TestProductIntegration(t *testing.T) {
	// Test Get Products
	reqGet, _ := http.NewRequest("GET", "/api/v1/products", nil)
	respGet := httptest.NewRecorder()
	r.ServeHTTP(respGet, reqGet)
	if respGet.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", respGet.Code)
	}
	var products []dto.ProductRes
	if err := json.Unmarshal(respGet.Body.Bytes(), &products); err != nil {
		t.Fatalf("failed to decode products: %v", err)
	}
	if len(products) != 18 {
		t.Fatalf("expected 18 seeded products, got %d", len(products))
	}

	// Test Get Product by ID with ?lang=zh (Product 4: L17 General Tso's Chicken)
	reqGetByID, _ := http.NewRequest("GET", "/api/v1/products/4?lang=zh", nil)
	respGetByID := httptest.NewRecorder()
	r.ServeHTTP(respGetByID, reqGetByID)
	if respGetByID.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", respGetByID.Code)
	}
	var p dto.ProductRes
	if err := json.Unmarshal(respGetByID.Body.Bytes(), &p); err != nil {
		t.Fatalf("failed to decode product: %v", err)
	}
	if p.ItemCode != "L17" || p.ProductName != "左宗鸡" || p.DefaultPriceCents != 1150 || len(p.Variants) != 2 {
		t.Fatalf("unexpected localized product response: %+v", p)
	}
}

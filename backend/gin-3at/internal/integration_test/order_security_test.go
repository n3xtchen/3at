package test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/n3xtchen/gin-3at/internal/dto"
	m "github.com/n3xtchen/gin-3at/internal/model"
)

func TestOrderRejectsInsufficientStockWithoutPartialWrites(t *testing.T) {
	var product m.Product
	if err := db.First(&product, 1).Error; err != nil {
		t.Fatalf("failed to load test product: %v", err)
	}
	var orderCountBefore int64
	var addressCountBefore int64
	db.Model(&m.Order{}).Count(&orderCountBefore)
	db.Model(&m.Address{}).Count(&addressCountBefore)

	response := performJSONRequest(http.MethodPost, "/api/v1/orders", map[string]interface{}{
		"address": map[string]string{
			"name":    "John Doe",
			"phone":   "12345678901",
			"address": "123 Main St",
		},
		"order_items": []map[string]interface{}{
			{"product_id": 1, "quantity": product.Stock + 1},
		},
	}, loginCookie)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected insufficient stock to return 400, got %d: %s", response.Code, response.Body.String())
	}

	var orderCountAfter int64
	var addressCountAfter int64
	db.Model(&m.Order{}).Count(&orderCountAfter)
	db.Model(&m.Address{}).Count(&addressCountAfter)
	if orderCountAfter != orderCountBefore || addressCountAfter != addressCountBefore {
		t.Fatalf("failed order must not create partial records: orders %d->%d addresses %d->%d", orderCountBefore, orderCountAfter, addressCountBefore, addressCountAfter)
	}

	var unchangedProduct m.Product
	if err := db.First(&unchangedProduct, 1).Error; err != nil {
		t.Fatalf("failed to reload product: %v", err)
	}
	if unchangedProduct.Stock != product.Stock {
		t.Fatalf("failed order must not change stock: before=%d after=%d", product.Stock, unchangedProduct.Stock)
	}
}

func TestOrderUsesServerPriceAndClearsCart(t *testing.T) {
	var product m.Product
	if err := db.First(&product, 3).Error; err != nil {
		t.Fatalf("failed to load test product: %v", err)
	}
	initialStock := product.Stock

	createdCart := performJSONRequest(http.MethodPost, "/api/v1/carts/create", map[string]int{
		"product_id": 3,
		"quantity":   2,
	}, loginCookie)
	if createdCart.Code != http.StatusCreated {
		t.Fatalf("expected cart setup to return 201, got %d: %s", createdCart.Code, createdCart.Body.String())
	}

	order := performJSONRequest(http.MethodPost, "/api/v1/orders", map[string]interface{}{
		"amount": 0,
		"address": map[string]string{
			"name":    "John Doe",
			"phone":   "12345678901",
			"address": "123 Main St",
		},
		"order_items": []map[string]interface{}{
			{"product_id": 3, "quantity": 2, "price": 0},
		},
	}, loginCookie)
	if order.Code != http.StatusCreated {
		t.Fatalf("expected order creation to return 201, got %d: %s", order.Code, order.Body.String())
	}

	ordersResponse := performJSONRequest(http.MethodGet, "/api/v1/orders", nil, loginCookie)
	if ordersResponse.Code != http.StatusOK {
		t.Fatalf("expected order list to return 200, got %d", ordersResponse.Code)
	}
	var orders []dto.OrderRes
	if err := json.Unmarshal(ordersResponse.Body.Bytes(), &orders); err != nil {
		t.Fatalf("failed to decode orders: %v", err)
	}
	if len(orders) == 0 || orders[0].Amount != product.Price*2 {
		t.Fatalf("server should calculate the order amount from product price: %+v", orders)
	}

	cart := performJSONRequest(http.MethodGet, "/api/v1/carts/list", nil, loginCookie)
	if cart.Code != http.StatusOK {
		t.Fatalf("expected cart list to return 200, got %d", cart.Code)
	}
	var cartResponse dto.CartRes
	if err := json.Unmarshal(cart.Body.Bytes(), &cartResponse); err != nil {
		t.Fatalf("failed to decode cart: %v", err)
	}
	for _, item := range cartResponse.Items {
		if item.ProductID == 3 {
			t.Fatalf("ordered cart item should be removed: %+v", cartResponse)
		}
	}

	var updatedProduct m.Product
	if err := db.First(&updatedProduct, 3).Error; err != nil {
		t.Fatalf("failed to reload test product: %v", err)
	}
	if updatedProduct.Stock != initialStock-2 {
		t.Fatalf("expected stock to decrease by 2, got before=%d after=%d", initialStock, updatedProduct.Stock)
	}
}

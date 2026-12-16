package test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/n3xtchen/gin-3at/internal/dto"
	m "github.com/n3xtchen/gin-3at/internal/model"
)

func TestOrderRejectsInsufficientStockWithoutPartialWrites(t *testing.T) {
	// Variant 9: Bar-B-Q Spare Ribs Large (8), limited stock = 5
	var variant m.ProductVariant
	if err := db.First(&variant, 9).Error; err != nil {
		t.Fatalf("failed to load test variant: %v", err)
	}
	if variant.Stock == nil {
		t.Fatalf("expected variant 9 to have limited stock")
	}
	initialStock := *variant.Stock

	var orderCountBefore int64
	var addressCountBefore int64
	db.Model(&m.Order{}).Count(&orderCountBefore)
	db.Model(&m.Address{}).Count(&addressCountBefore)

	response := performJSONRequest(http.MethodPost, "/api/v1/orders", map[string]any{
		"address": map[string]string{
			"name":    "John Doe",
			"phone":   "9735550188",
			"address": "123 Main St",
		},
		"order_items": []map[string]any{
			{"variant_id": 9, "quantity": initialStock + 1},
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

	var unchangedVariant m.ProductVariant
	if err := db.First(&unchangedVariant, 9).Error; err != nil {
		t.Fatalf("failed to reload variant: %v", err)
	}
	if *unchangedVariant.Stock != initialStock {
		t.Fatalf("failed order must not change stock: before=%d after=%d", initialStock, *unchangedVariant.Stock)
	}
}

func TestOrderRejectsDeliveryBelowMinimumSubtotal(t *testing.T) {
	// Variant 1: 195 cents * 2 = 390 cents < 1500 cents ($15.00)
	response := performJSONRequest(http.MethodPost, "/api/v1/orders", map[string]any{
		"is_delivery": true,
		"address": map[string]string{
			"name":    "John Doe",
			"phone":   "9735550188",
			"address": "123 Main St",
		},
		"order_items": []map[string]any{
			{"variant_id": 1, "quantity": 2},
		},
	}, loginCookie)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected delivery below $15.00 to return 400, got %d: %s", response.Code, response.Body.String())
	}
}

func TestOrderUsesServerPriceFreezesSnapshotAndClearsCart(t *testing.T) {
	// Variant 7: A1 Fried Shrimp & Crab Stick (850 cents, limited stock=20)
	// + option 10 (w. Fried Rice +75 cents) => unit 925 cents * 2 = 1850 cents
	// + delivery fee 300 cents + tip 200 cents => total 2350 cents
	var variant m.ProductVariant
	if err := db.First(&variant, 7).Error; err != nil {
		t.Fatalf("failed to load test variant: %v", err)
	}
	initialStock := *variant.Stock

	createdCart := performJSONRequest(http.MethodPost, "/api/v1/carts/create", map[string]any{
		"variant_id": 7,
		"quantity":   2,
		"selected_modifiers": []map[string]uint{
			{"group_id": 5, "option_id": 10},
		},
	}, loginCookie)
	if createdCart.Code != http.StatusCreated {
		t.Fatalf("expected cart setup to return 201, got %d: %s", createdCart.Code, createdCart.Body.String())
	}

	order := performJSONRequest(http.MethodPost, "/api/v1/orders", map[string]any{
		"service_type": "delivery",
		"is_delivery":  true,
		"tip_cents":    200,
		"address": map[string]string{
			"name":    "John Doe",
			"phone":   "(973) 555-0188",
			"address": "123 Main St",
		},
		"order_items": []map[string]any{
			{
				"variant_id": 7,
				"quantity":   2,
				"selected_modifiers": []map[string]uint{
					{"group_id": 5, "option_id": 10},
				},
			},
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
	if len(orders) == 0 || orders[0].SubtotalCents != 1850 || orders[0].DeliveryFeeCents != 300 || orders[0].TipCents != 200 || orders[0].TotalCents != 2350 || orders[0].ServiceType != "delivery" {
		t.Fatalf("server should calculate exact cents total with delivery fee and service_type: %+v", orders)
	}
	if orders[0].Address.Phone != "+19735550188" {
		t.Fatalf("expected normalized E.164 US phone +19735550188, got %q", orders[0].Address.Phone)
	}
	if len(orders[0].Items) != 1 || orders[0].Items[0].ItemCode != "A1" || orders[0].Items[0].StockDeductedQty != 2 || len(orders[0].Items[0].SelectedModifiers) != 1 {
		t.Fatalf("order item snapshot mismatch: %+v", orders[0].Items)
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
		if item.VariantID == 7 {
			t.Fatalf("ordered cart item should be removed: %+v", cartResponse)
		}
	}

	var updatedVariant m.ProductVariant
	if err := db.First(&updatedVariant, 7).Error; err != nil {
		t.Fatalf("failed to reload test variant: %v", err)
	}
	if *updatedVariant.Stock != initialStock-2 {
		t.Fatalf("expected stock to decrease by 2, got before=%d after=%d", initialStock, *updatedVariant.Stock)
	}
}

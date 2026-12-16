package test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/n3xtchen/gin-3at/internal/dto"
	m "github.com/n3xtchen/gin-3at/internal/model"
	"github.com/n3xtchen/gin-3at/internal/service"
)

func TestPickupAllowsEmptyAddressAndDeliveryRequiresAddress(t *testing.T) {
	// Pickup without street address -> 201
	pickupResp := performJSONRequest(http.MethodPost, "/api/v1/orders", map[string]any{
		"service_type": "pickup",
		"address": map[string]string{
			"name":    "Alice Pickup",
			"phone":   "973-555-0199",
			"address": "",
		},
		"order_items": []map[string]any{
			{"variant_id": 1, "quantity": 1},
		},
	}, loginCookie)
	if pickupResp.Code != http.StatusCreated {
		t.Fatalf("expected pickup without street address to succeed (201), got %d: %s", pickupResp.Code, pickupResp.Body.String())
	}

	// Delivery without street address -> 400
	deliveryResp := performJSONRequest(http.MethodPost, "/api/v1/orders", map[string]any{
		"service_type": "delivery",
		"address": map[string]string{
			"name":    "Bob Delivery",
			"phone":   "973-555-0199",
			"address": "   ",
		},
		"order_items": []map[string]any{
			{"variant_id": 1, "quantity": 10},
		},
	}, loginCookie)
	if deliveryResp.Code != http.StatusBadRequest {
		t.Fatalf("expected delivery without street address to return 400, got %d: %s", deliveryResp.Code, deliveryResp.Body.String())
	}
}

func TestScheduleOrderRejectsMissingScheduledAt(t *testing.T) {
	// Variant 5 is L17 Lunch Platter (schedule_key = "lunch_window")
	resp := performJSONRequest(http.MethodPost, "/api/v1/orders", map[string]any{
		"service_type":     "pickup",
		"fulfillment_mode": "schedule",
		"address": map[string]string{
			"name":  "Sneaky Diner",
			"phone": "(973) 555-0188",
		},
		"order_items": []map[string]any{
			{
				"variant_id": 5,
				"quantity":   1,
				"selected_modifiers": []map[string]uint{
					{"group_id": 3, "option_id": 6},
				},
			},
		},
	}, loginCookie)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected schedule order without scheduled_at to be rejected (400), got %d: %s", resp.Code, resp.Body.String())
	}
}

func TestOrderQuoteEndpoint(t *testing.T) {
	// Delivery below $15 minimum: 2 * 195 = 390 cents
	belowMinResp := performJSONRequest(http.MethodPost, "/api/v1/orders/quote", map[string]any{
		"service_type": "delivery",
		"tip_cents":    150,
		"order_items": []map[string]any{
			{"variant_id": 1, "quantity": 2},
		},
	}, nil)
	if belowMinResp.Code != http.StatusOK {
		t.Fatalf("expected quote 200, got %d: %s", belowMinResp.Code, belowMinResp.Body.String())
	}
	var quote dto.OrderQuoteRes
	if err := json.Unmarshal(belowMinResp.Body.Bytes(), &quote); err != nil {
		t.Fatalf("failed to decode quote response: %v", err)
	}
	if quote.SubtotalCents != 390 || quote.DeliveryFeeCents != 300 || quote.TipCents != 150 || quote.MeetsDeliveryMinimum || quote.AmountToDeliveryMinimumCents != 1110 {
		t.Fatalf("unexpected delivery quote: %+v", quote)
	}

	// Pickup quote: no delivery fee, always meets minimum
	pickupResp := performJSONRequest(http.MethodPost, "/api/v1/orders/quote", map[string]any{
		"service_type": "pickup",
		"order_items": []map[string]any{
			{"variant_id": 1, "quantity": 2},
		},
	}, nil)
	if pickupResp.Code != http.StatusOK {
		t.Fatalf("expected pickup quote 200, got %d: %s", pickupResp.Code, pickupResp.Body.String())
	}
	var pickupQuote dto.OrderQuoteRes
	if err := json.Unmarshal(pickupResp.Body.Bytes(), &pickupQuote); err != nil {
		t.Fatalf("failed to decode pickup quote: %v", err)
	}
	if pickupQuote.DeliveryFeeCents != 0 || !pickupQuote.MeetsDeliveryMinimum || pickupQuote.ServiceType != "pickup" {
		t.Fatalf("unexpected pickup quote: %+v", pickupQuote)
	}
}

func TestStoreInfoEndpoint(t *testing.T) {
	resp := performJSONRequest(http.MethodGet, "/api/v1/store/info", nil, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected store info 200, got %d: %s", resp.Code, resp.Body.String())
	}
	var info service.StoreInfo
	if err := json.Unmarshal(resp.Body.Bytes(), &info); err != nil {
		t.Fatalf("failed to decode store info: %v", err)
	}
	if info.Timezone != "America/New_York" || info.DeliveryFeeCents != 300 || info.MinDeliverySubtotalCents != 1500 || info.Phone == "" || info.Address == "" {
		t.Fatalf("unexpected store info: %+v", info)
	}
	if info.LunchWindow.Start != "11:00" || info.LunchWindow.End != "15:00" {
		t.Fatalf("unexpected lunch window: %+v", info.LunchWindow)
	}
}

func TestCartListReturnsAvailabilityBySchedule(t *testing.T) {
	// Clear cart first
	_ = performJSONRequest(http.MethodPost, "/api/v1/carts/clear", nil, loginCookie)

	// Add L17 Lunch Platter (variant_id=5, lunch_window)
	addResp := performJSONRequest(http.MethodPost, "/api/v1/carts/create", map[string]any{
		"variant_id": 5,
		"quantity":   1,
		"selected_modifiers": []map[string]uint{
			{"group_id": 3, "option_id": 6},
		},
	}, loginCookie)
	if addResp.Code != http.StatusCreated {
		t.Fatalf("expected cart add 201, got %d: %s", addResp.Code, addResp.Body.String())
	}

	loc, _ := time.LoadLocation("America/New_York")
	lunchSlot := time.Date(2026, 12, 16, 12, 30, 0, 0, loc).Format(time.RFC3339)  // Wed 12:30 PM -> orderable
	dinnerSlot := time.Date(2026, 12, 16, 18, 30, 0, 0, loc).Format(time.RFC3339) // Wed 6:30 PM -> LUNCH_ONLY

	respLunch := performJSONRequest(http.MethodGet, "/api/v1/carts/list?fulfillment_mode=schedule&scheduled_at="+url.QueryEscape(lunchSlot), nil, loginCookie)
	if respLunch.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", respLunch.Code)
	}
	var cartLunch dto.CartRes
	_ = json.Unmarshal(respLunch.Body.Bytes(), &cartLunch)
	if len(cartLunch.Items) != 1 || !cartLunch.Items[0].IsOrderable {
		t.Fatalf("expected lunch item to be orderable during lunch slot, got %+v", cartLunch.Items)
	}

	respDinner := performJSONRequest(http.MethodGet, "/api/v1/carts/list?fulfillment_mode=schedule&scheduled_at="+url.QueryEscape(dinnerSlot), nil, loginCookie)
	if respDinner.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", respDinner.Code)
	}
	var cartDinner dto.CartRes
	_ = json.Unmarshal(respDinner.Body.Bytes(), &cartDinner)
	if len(cartDinner.Items) != 1 || cartDinner.Items[0].IsOrderable || cartDinner.Items[0].UnavailableReason != "LUNCH_ONLY" {
		t.Fatalf("expected lunch item to be LUNCH_ONLY during dinner slot, got %+v", cartDinner.Items)
	}

	_ = performJSONRequest(http.MethodPost, "/api/v1/carts/clear", nil, loginCookie)
}

func TestASAPOrderRejectedWhenStoreClosed(t *testing.T) {
	var orig m.StoreSchedule
	if err := db.Where("schedule_key = ?", "store_hours").First(&orig).Error; err != nil {
		t.Fatalf("failed to load store_hours: %v", err)
	}
	defer func() {
		db.Save(&orig)
	}()

	// Temporarily mark store_hours as closed (empty rules)
	closed := orig
	closed.Rules = []m.ScheduleRule{}
	if err := db.Save(&closed).Error; err != nil {
		t.Fatalf("failed to set closed store_hours: %v", err)
	}

	resp := performJSONRequest(http.MethodPost, "/api/v1/orders", map[string]any{
		"service_type":     "pickup",
		"fulfillment_mode": "asap",
		"address": map[string]string{
			"name":    "Late Night Guest",
			"phone":   "(973) 555-0188",
			"address": "",
		},
		"order_items": []map[string]any{
			{"variant_id": 1, "quantity": 1},
		},
	}, loginCookie)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected closed-store ASAP order to be rejected (400), got %d: %s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), "Store is currently closed") {
		t.Fatalf("expected closed store message, got %s", resp.Body.String())
	}
}

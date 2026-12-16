package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	m "github.com/n3xtchen/gin-3at/internal/model"
)

func TestPaymentFlow_CreateIntentWebhookAndCancel(t *testing.T) {
	paymentGateway.configured = true
	t.Cleanup(func() {
		paymentGateway.configured = true
	})

	// 1. Unauthenticated create-intent returns 401
	unauthReq, _ := http.NewRequest("POST", "/api/v1/payments/create-intent", bytes.NewBufferString(`{}`))
	unauthReq.Header.Set("Content-Type", "application/json")
	unauthResp := httptest.NewRecorder()
	r.ServeHTTP(unauthResp, unauthReq)
	if unauthResp.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated create-intent, got %d", unauthResp.Code)
	}

	// 使用限量规格 Variant 8 (Bar-B-Q Spare Ribs Small, 895 cents, stock=15) 和不限库存规格 Variant 1 (Egg Roll, 195 cents, stock=NULL)
	var limitedVariant m.ProductVariant
	if err := db.First(&limitedVariant, 8).Error; err != nil {
		t.Fatalf("failed to load variant 8: %v", err)
	}
	initialStock := *limitedVariant.Stock

	payload, _ := json.Marshal(map[string]any{
		"address": map[string]string{
			"name":    "Pay User",
			"phone":   "973-555-0188",
			"address": "123 Stripe St",
		},
		"order_items": []map[string]any{
			{"variant_id": 8, "quantity": 2}, // 2 * 895 = 1790, stock_deducted_qty = 2
			{"variant_id": 1, "quantity": 1}, // 1 * 195 = 195, stock_deducted_qty = 0
		},
	})

	// 2. Unconfigured gateway returns 503
	paymentGateway.configured = false
	req503, _ := http.NewRequest("POST", "/api/v1/payments/create-intent", bytes.NewBuffer(payload))
	req503.Header.Set("Content-Type", "application/json")
	for _, c := range loginCookie {
		req503.AddCookie(c)
	}
	resp503 := httptest.NewRecorder()
	r.ServeHTTP(resp503, req503)
	if resp503.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when gateway unconfigured, got %d (%s)", resp503.Code, resp503.Body.String())
	}

	// 3. Configured create-intent creates unpaid order, deducts limited stock, returns total_cents & client_secret
	paymentGateway.configured = true
	reqCreate, _ := http.NewRequest("POST", "/api/v1/payments/create-intent", bytes.NewBuffer(payload))
	reqCreate.Header.Set("Content-Type", "application/json")
	for _, c := range loginCookie {
		reqCreate.AddCookie(c)
	}
	respCreate := httptest.NewRecorder()
	r.ServeHTTP(respCreate, reqCreate)
	if respCreate.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (%s)", respCreate.Code, respCreate.Body.String())
	}

	var createRes struct {
		OrderID      int    `json:"order_id"`
		TotalCents   int64  `json:"total_cents"`
		ClientSecret string `json:"client_secret"`
	}
	if err := json.Unmarshal(respCreate.Body.Bytes(), &createRes); err != nil {
		t.Fatalf("failed to decode create-intent response: %v", err)
	}
	if createRes.OrderID <= 0 || createRes.TotalCents != 1985 || createRes.ClientSecret == "" {
		t.Fatalf("expected order_id, total_cents=1985 and client_secret, got %+v", createRes)
	}

	var orderModel m.Order
	if err := db.First(&orderModel, createRes.OrderID).Error; err != nil {
		t.Fatalf("failed to load created order: %v", err)
	}
	if orderModel.PaymentIntentID == nil || *orderModel.PaymentIntentID == "" {
		t.Fatalf("expected payment_intent_id to be saved on order")
	}
	if orderModel.Status != uint(e.OrderStatusUnpaid) {
		t.Fatalf("expected unpaid status, got %d", orderModel.Status)
	}

	var afterCreateVariant m.ProductVariant
	if err := db.First(&afterCreateVariant, 8).Error; err != nil {
		t.Fatalf("failed to reload variant 8: %v", err)
	}
	if *afterCreateVariant.Stock != initialStock-2 {
		t.Fatalf("expected stock %d, got %d", initialStock-2, *afterCreateVariant.Stock)
	}

	// 4. Invalid webhook signature returns 400
	badWebhookReq, _ := http.NewRequest("POST", "/api/v1/webhooks/stripe", bytes.NewBufferString(`{}`))
	badWebhookReq.Header.Set("Stripe-Signature", "invalid")
	badWebhookResp := httptest.NewRecorder()
	r.ServeHTTP(badWebhookResp, badWebhookReq)
	if badWebhookResp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid signature, got %d", badWebhookResp.Code)
	}

	// 5. Valid payment_intent.succeeded webhook marks order as Paid (idempotently)
	whBody, _ := json.Marshal(map[string]string{
		"Type":            "payment_intent.succeeded",
		"PaymentIntentID": *orderModel.PaymentIntentID,
	})
	for i := 0; i < 2; i++ {
		whReq, _ := http.NewRequest("POST", "/api/v1/webhooks/stripe", bytes.NewBuffer(whBody))
		whReq.Header.Set("Stripe-Signature", "valid-test-sig")
		whResp := httptest.NewRecorder()
		r.ServeHTTP(whResp, whReq)
		if whResp.Code != http.StatusOK {
			t.Fatalf("expected 200 for webhook attempt %d, got %d (%s)", i, whResp.Code, whResp.Body.String())
		}
	}

	if err := db.First(&orderModel, createRes.OrderID).Error; err != nil {
		t.Fatalf("failed to reload order: %v", err)
	}
	if orderModel.Status != uint(e.OrderStatusPaid) {
		t.Fatalf("expected paid status (2), got %d", orderModel.Status)
	}

	// 6. Cannot cancel an already paid order
	cancelPaidReq, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/payments/%d/cancel", createRes.OrderID), nil)
	for _, c := range loginCookie {
		cancelPaidReq.AddCookie(c)
	}
	cancelPaidResp := httptest.NewRecorder()
	r.ServeHTTP(cancelPaidResp, cancelPaidReq)
	if cancelPaidResp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 canceling paid order, got %d", cancelPaidResp.Code)
	}

	// 7. Create a second unpaid order and cancel it -> restores limited variant stock only (unlimited variant stays NULL)
	reqCreate2, _ := http.NewRequest("POST", "/api/v1/payments/create-intent", bytes.NewBuffer(payload))
	reqCreate2.Header.Set("Content-Type", "application/json")
	for _, c := range loginCookie {
		reqCreate2.AddCookie(c)
	}
	respCreate2 := httptest.NewRecorder()
	r.ServeHTTP(respCreate2, reqCreate2)
	if respCreate2.Code != http.StatusCreated {
		t.Fatalf("expected 201 for second order, got %d", respCreate2.Code)
	}
	var createRes2 struct {
		OrderID int `json:"order_id"`
	}
	_ = json.Unmarshal(respCreate2.Body.Bytes(), &createRes2)

	cancelReq, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/payments/%d/cancel", createRes2.OrderID), nil)
	for _, c := range loginCookie {
		cancelReq.AddCookie(c)
	}
	cancelResp := httptest.NewRecorder()
	r.ServeHTTP(cancelResp, cancelReq)
	if cancelResp.Code != http.StatusOK {
		t.Fatalf("expected 200 canceling unpaid order, got %d (%s)", cancelResp.Code, cancelResp.Body.String())
	}

	var canceledOrder m.Order
	if err := db.First(&canceledOrder, createRes2.OrderID).Error; err != nil {
		t.Fatalf("failed to reload canceled order: %v", err)
	}
	if canceledOrder.Status != uint(e.OrderStatusCancelled) {
		t.Fatalf("expected canceled status (3), got %d", canceledOrder.Status)
	}

	var restoredLimited m.ProductVariant
	if err := db.First(&restoredLimited, 8).Error; err != nil {
		t.Fatalf("failed to reload variant 8: %v", err)
	}
	if *restoredLimited.Stock != initialStock-2 {
		t.Fatalf("expected restored limited stock %d, got %d", initialStock-2, *restoredLimited.Stock)
	}

	var unlimitedVariant m.ProductVariant
	if err := db.First(&unlimitedVariant, 1).Error; err != nil {
		t.Fatalf("failed to reload variant 1: %v", err)
	}
	if unlimitedVariant.Stock != nil {
		t.Fatalf("unlimited stock variant must remain nil after cancel, got %d", *unlimitedVariant.Stock)
	}
}

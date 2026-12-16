package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	"github.com/n3xtchen/gin-3at/internal/infrastructure/payment"
	"github.com/n3xtchen/gin-3at/internal/service"
)

type mockPaymentService struct {
	createErr  error
	cancelErr  error
	syncErr    error
	webhookErr error
}

func (m *mockPaymentService) CreatePaymentIntent(_ context.Context, order *e.Order) (*service.CreatePaymentResult, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}
	return &service.CreatePaymentResult{
		OrderID:      12,
		OrderNumber:  "ORD-12",
		TotalCents:   9950,
		ClientSecret: "pi_123_secret_456",
	}, nil
}

func (m *mockPaymentService) CancelOrderPayment(_ context.Context, _, _ int) error {
	return m.cancelErr
}

func (m *mockPaymentService) SyncOrderPayment(_ context.Context, _, _ int) error {
	return m.syncErr
}

func (m *mockPaymentService) HandleWebhook(_ context.Context, _ []byte, _ string) error {
	return m.webhookErr
}

func TestPaymentHandler(t *testing.T) {
	t.Run("CreateIntent returns 503 when unconfigured", func(t *testing.T) {
		h := NewPaymentHandler(&mockPaymentService{createErr: service.ErrPaymentNotConfigured})
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("userID", 1)
		MockJsonPost(ctx, map[string]interface{}{
			"address": map[string]string{
				"name":    "John",
				"phone":   "973-555-0188",
				"address": "123 St",
			},
			"order_items": []map[string]interface{}{
				{"variant_id": 1, "quantity": 1},
			},
		})
		h.CreateIntent(ctx)
		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("expected 503, got %d", w.Code)
		}
	})

	t.Run("Webhook returns 400 on invalid signature", func(t *testing.T) {
		h := NewPaymentHandler(&mockPaymentService{webhookErr: payment.ErrInvalidWebhookSignature})
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Request = httptest.NewRequest("POST", "/api/v1/webhooks/stripe", bytes.NewBufferString(`{}`))
		h.Webhook(ctx)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", w.Code)
		}
	})

	t.Run("Cancel returns 400 on invalid order id", func(t *testing.T) {
		h := NewPaymentHandler(&mockPaymentService{})
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("userID", 1)
		h.Cancel(ctx)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", w.Code)
		}
	})

	t.Run("Cancel returns 200 on idempotent success", func(t *testing.T) {
		h := NewPaymentHandler(&mockPaymentService{})
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("userID", 1)
		ctx.Params = gin.Params{{Key: "id", Value: "42"}}
		h.Cancel(ctx)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
	})

	t.Run("Cancel returns 400 when order state is invalid", func(t *testing.T) {
		h := NewPaymentHandler(&mockPaymentService{cancelErr: service.ErrOrderStateInvalid})
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("userID", 1)
		ctx.Params = gin.Params{{Key: "id", Value: "42"}}
		h.Cancel(ctx)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", w.Code)
		}
	})

	t.Run("Cancel returns 404 when order not found", func(t *testing.T) {
		h := NewPaymentHandler(&mockPaymentService{cancelErr: service.ErrOrderNotFound})
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("userID", 1)
		ctx.Params = gin.Params{{Key: "id", Value: "42"}}
		h.Cancel(ctx)
		if w.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", w.Code)
		}
	})

	t.Run("Sync returns 400 on invalid order id", func(t *testing.T) {
		h := NewPaymentHandler(&mockPaymentService{})
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("userID", 1)
		h.Sync(ctx)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", w.Code)
		}
	})

	t.Run("Sync returns 200 on success", func(t *testing.T) {
		h := NewPaymentHandler(&mockPaymentService{})
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("userID", 1)
		ctx.Params = gin.Params{{Key: "id", Value: "42"}}
		h.Sync(ctx)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
	})

	t.Run("Sync returns 404 when order not found", func(t *testing.T) {
		h := NewPaymentHandler(&mockPaymentService{syncErr: service.ErrOrderNotFound})
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("userID", 1)
		ctx.Params = gin.Params{{Key: "id", Value: "42"}}
		h.Sync(ctx)
		if w.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", w.Code)
		}
	})
}

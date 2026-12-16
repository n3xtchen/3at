package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-contrib/sessions"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	"github.com/n3xtchen/gin-3at/internal/dto"
	"github.com/n3xtchen/gin-3at/internal/service"
)

var (
	orderMock = map[string]interface{}{
		"address": map[string]interface{}{
			"name":    "John Doe",
			"phone":   "(973) 555-0188",
			"address": "123 Main St",
		},
		"order_items": []map[string]interface{}{
			{
				"variant_id": 1,
				"quantity":   2,
			}, {
				"variant_id": 2,
				"quantity":   1,
				"selected_modifiers": []map[string]int{
					{"group_id": 1, "option_id": 1},
				},
			},
		},
	}
)

type OrderServiceMock struct{}

func (m *OrderServiceMock) CreateOrder(order *e.Order) error {
	return nil
}

func (m *OrderServiceMock) QuoteOrder(order *e.Order) (*service.OrderQuoteResult, error) {
	return &service.OrderQuoteResult{
		ServiceType:              "pickup",
		IsDelivery:               false,
		FulfillmentMode:          "asap",
		SubtotalCents:            1165,
		TaxCents:                 77,
		TotalCents:               1242,
		MinDeliverySubtotalCents: 1500,
		MeetsDeliveryMinimum:     true,
	}, nil
}

func (m *OrderServiceMock) ListOrdersByBuyerID(buyerID int) ([]*e.Order, error) {
	return []*e.Order{}, nil
}

func (m *OrderServiceMock) GetOrderDetail(orderID int) (*e.Order, error) {
	return &e.Order{
		ID:            orderID,
		SubtotalCents: 1165,
		TotalCents:    1165,
		Address: e.Address{
			Name:    "John Doe",
			Phone:   "12345678901",
			Address: "123 Main St",
		},
		Items: []e.OrderItem{
			{
				ProductID:      1,
				VariantID:      1,
				Quantity:       2,
				BasePriceCents: 195,
				UnitPriceCents: 195,
				SubtotalCents:  390,
			},
		},
	}, nil
}

func TestOrderHandler_Save(t *testing.T) {
	orderHandler := NewOrderHandler(&OrderServiceMock{})

	w := httptest.NewRecorder()
	ctx := GetTestGinContextWithSession(w)

	session := sessions.Default(ctx)
	session.Set("userID", 1)
	session.Save()

	MockJsonPost(ctx, orderMock)
	orderHandler.Save(ctx)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status code %d, got %d: %s", http.StatusCreated, w.Code, w.Body.String())
	}
}

func TestOrderDTO(t *testing.T) {
	var orderReq dto.CreateOrderReq

	w := httptest.NewRecorder()
	ctx := GetTestGinContext(w)

	MockJsonPost(ctx, orderMock)

	if err := ctx.ShouldBindJSON(&orderReq); err != nil {
		t.Fatalf("Failed to bind JSON: %v", err)
	}
}

func TestOrderHandler_InvalidUserIDDoesNotPanic(t *testing.T) {
	orderHandler := NewOrderHandler(&OrderServiceMock{})

	for _, name := range []string{"missing", "invalid_type"} {
		t.Run("List_"+name, func(t *testing.T) {
			w := httptest.NewRecorder()
			ctx := GetTestGinContext(w)
			if name == "invalid_type" {
				ctx.Set("userID", "not-an-int")
			}
			orderHandler.List(ctx)
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("expected 401, got %d", w.Code)
			}
		})

		t.Run("Detail_"+name, func(t *testing.T) {
			w := httptest.NewRecorder()
			ctx := GetTestGinContext(w)
			if name == "invalid_type" {
				ctx.Set("userID", "not-an-int")
			}
			orderHandler.Detail(ctx)
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("expected 401, got %d", w.Code)
			}
		})
	}
}

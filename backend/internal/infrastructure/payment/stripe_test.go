package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stripe/stripe-go/v82"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func jsonResponse(statusCode int, body any) *http.Response {
	b, _ := json.Marshal(body)
	return &http.Response{
		StatusCode: statusCode,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(b)),
	}
}

func newTestStripeGateway(rt roundTripFunc) *StripeGateway {
	httpClient := &http.Client{
		Timeout:   defaultStripeHTTPTimeout,
		Transport: rt,
	}
	backends := stripe.NewBackendsWithConfig(&stripe.BackendConfig{
		HTTPClient:        httpClient,
		URL:               stripe.String("https://api.stripe.test"),
		MaxNetworkRetries: stripe.Int64(0),
	})
	client := stripe.NewClient("sk_test_123", stripe.WithBackends(backends))
	return &StripeGateway{
		client:     client,
		httpClient: httpClient,
		secretKey:  "sk_test_123",
	}
}

func TestNewStripeGateway_ConfiguresHTTPTimeout(t *testing.T) {
	gw := NewStripeGateway("sk_test_123", "whsec_123")
	if !gw.IsConfigured() {
		t.Fatalf("expected gateway to be configured")
	}
	if gw.httpClient == nil {
		t.Fatalf("expected httpClient to be initialized")
	}
	if gw.httpClient.Timeout != defaultStripeHTTPTimeout {
		t.Fatalf("expected timeout %v, got %v", defaultStripeHTTPTimeout, gw.httpClient.Timeout)
	}
}

func TestStripeGateway_CreatePaymentIntent_SetsIdempotencyKey(t *testing.T) {
	var gotIdempotencyKey string
	gw := newTestStripeGateway(func(r *http.Request) (*http.Response, error) {
		gotIdempotencyKey = r.Header.Get("Idempotency-Key")
		return jsonResponse(http.StatusOK, map[string]any{
			"id":            "pi_test_001",
			"object":        "payment_intent",
			"client_secret": "pi_test_001_secret",
		}), nil
	})

	res, err := gw.CreatePaymentIntent(context.Background(), 1999, "usd", 42, "ORD-2026-0042")
	if err != nil {
		t.Fatalf("CreatePaymentIntent failed: %v", err)
	}
	if res.ID != "pi_test_001" || res.ClientSecret != "pi_test_001_secret" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if gotIdempotencyKey != "pi-create-ORD-2026-0042" {
		t.Fatalf("expected Idempotency-Key pi-create-ORD-2026-0042, got %q", gotIdempotencyKey)
	}

	t.Run("falls back to orderID when orderNumber is empty", func(t *testing.T) {
		var fallbackKey string
		gwFallback := newTestStripeGateway(func(r *http.Request) (*http.Response, error) {
			fallbackKey = r.Header.Get("Idempotency-Key")
			return jsonResponse(http.StatusOK, map[string]any{
				"id":            "pi_test_002",
				"object":        "payment_intent",
				"client_secret": "pi_test_002_secret",
			}), nil
		})
		if _, err := gwFallback.CreatePaymentIntent(context.Background(), 1999, "usd", 42, ""); err != nil {
			t.Fatalf("CreatePaymentIntent failed: %v", err)
		}
		if fallbackKey != "pi-create-order-42" {
			t.Fatalf("expected fallback Idempotency-Key pi-create-order-42, got %q", fallbackKey)
		}
	})
}

func TestStripeGateway_CancelPaymentIntent_IdempotentWhenAlreadyCanceled(t *testing.T) {
	t.Run("returns nil when Stripe reports already canceled", func(t *testing.T) {
		gw := newTestStripeGateway(func(r *http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusBadRequest, map[string]any{
				"error": map[string]any{
					"type":    "invalid_request_error",
					"code":    "payment_intent_unexpected_state",
					"message": "You cannot cancel this PaymentIntent because it has a status of canceled.",
					"payment_intent": map[string]any{
						"id":     "pi_canceled_1",
						"status": "canceled",
					},
				},
			}), nil
		})

		if err := gw.CancelPaymentIntent(context.Background(), "pi_canceled_1"); err != nil {
			t.Fatalf("expected nil for already-canceled PaymentIntent, got %v", err)
		}
	})

	t.Run("returns nil when PaymentIntent is nil in error but message indicates canceled", func(t *testing.T) {
		gw := newTestStripeGateway(func(r *http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusBadRequest, map[string]any{
				"error": map[string]any{
					"type":    "invalid_request_error",
					"code":    "payment_intent_unexpected_state",
					"message": "You cannot cancel this PaymentIntent because it has a status of canceled.",
				},
			}), nil
		})

		if err := gw.CancelPaymentIntent(context.Background(), "pi_canceled_fallback"); err != nil {
			t.Fatalf("expected nil for already-canceled fallback message, got %v", err)
		}
	})

	t.Run("returns error when Stripe reports succeeded", func(t *testing.T) {
		gw := newTestStripeGateway(func(r *http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusBadRequest, map[string]any{
				"error": map[string]any{
					"type":    "invalid_request_error",
					"code":    "payment_intent_unexpected_state",
					"message": "You cannot cancel this PaymentIntent because it has a status of succeeded.",
					"payment_intent": map[string]any{
						"id":     "pi_succeeded_1",
						"status": "succeeded",
					},
				},
			}), nil
		})

		if err := gw.CancelPaymentIntent(context.Background(), "pi_succeeded_1"); err == nil {
			t.Fatalf("expected error when PaymentIntent is already succeeded")
		}
	})
}

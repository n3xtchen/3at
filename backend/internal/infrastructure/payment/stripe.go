package payment

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/webhook"

	"github.com/n3xtchen/gin-3at/internal/service"
)

type StripeGateway struct {
	client        *stripe.Client
	secretKey     string
	webhookSecret string
}

func NewStripeGateway(secretKey, webhookSecret string) *StripeGateway {
	var client *stripe.Client
	if secretKey != "" {
		client = stripe.NewClient(secretKey)
	}
	return &StripeGateway{
		client:        client,
		secretKey:     secretKey,
		webhookSecret: webhookSecret,
	}
}

func (g *StripeGateway) IsConfigured() bool {
	return g.client != nil && g.secretKey != ""
}

func (g *StripeGateway) CreatePaymentIntent(ctx context.Context, amountCents int64, currency string, orderID int, orderNumber string) (*service.PaymentIntentResult, error) {
	if !g.IsConfigured() {
		return nil, service.ErrPaymentNotConfigured
	}

	params := &stripe.PaymentIntentCreateParams{
		Amount:   stripe.Int64(amountCents),
		Currency: stripe.String(currency),
		AutomaticPaymentMethods: &stripe.PaymentIntentCreateAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},
		Metadata: map[string]string{
			"order_id":     strconv.Itoa(orderID),
			"order_number": orderNumber,
		},
	}

	pi, err := g.client.V1PaymentIntents.Create(ctx, params)
	if err != nil {
		return nil, err
	}

	return &service.PaymentIntentResult{
		ID:           pi.ID,
		ClientSecret: pi.ClientSecret,
	}, nil
}

func (g *StripeGateway) CancelPaymentIntent(ctx context.Context, paymentIntentID string) error {
	if !g.IsConfigured() {
		return service.ErrPaymentNotConfigured
	}

	_, err := g.client.V1PaymentIntents.Cancel(ctx, paymentIntentID, nil)
	return err
}

func (g *StripeGateway) GetPaymentIntentStatus(ctx context.Context, paymentIntentID string) (string, error) {
	if !g.IsConfigured() {
		return "", service.ErrPaymentNotConfigured
	}

	pi, err := g.client.V1PaymentIntents.Retrieve(ctx, paymentIntentID, nil)
	if err != nil {
		return "", err
	}
	return string(pi.Status), nil
}

var ErrInvalidWebhookSignature = errors.New("invalid stripe webhook signature")

func (g *StripeGateway) ParseWebhookEvent(payload []byte, signature string) (*service.WebhookEvent, error) {
	if g.webhookSecret == "" {
		return nil, service.ErrPaymentNotConfigured
	}

	event, err := webhook.ConstructEventWithOptions(payload, signature, g.webhookSecret, webhook.ConstructEventOptions{
		IgnoreAPIVersionMismatch: true,
	})
	if err != nil {
		return nil, ErrInvalidWebhookSignature
	}

	var pi stripe.PaymentIntent
	if len(event.Data.Raw) > 0 {
		_ = json.Unmarshal(event.Data.Raw, &pi)
	}

	return &service.WebhookEvent{
		Type:            string(event.Type),
		PaymentIntentID: pi.ID,
	}, nil
}

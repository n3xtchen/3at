package payment

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/webhook"

	"github.com/n3xtchen/gin-3at/internal/service"
)

const defaultStripeHTTPTimeout = 15 * time.Second

type StripeGateway struct {
	client        *stripe.Client
	httpClient    *http.Client
	secretKey     string
	webhookSecret string
}

func NewStripeGateway(secretKey, webhookSecret string) *StripeGateway {
	var (
		client     *stripe.Client
		httpClient *http.Client
	)
	if secretKey != "" {
		httpClient = &http.Client{
			Timeout: defaultStripeHTTPTimeout,
		}
		client = stripe.NewClient(secretKey, stripe.WithBackends(stripe.NewBackends(httpClient)))
	}
	return &StripeGateway{
		client:        client,
		httpClient:    httpClient,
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
	if key := buildPaymentIntentIdempotencyKey(orderID, orderNumber); key != "" {
		params.SetIdempotencyKey(key)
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

func buildPaymentIntentIdempotencyKey(orderID int, orderNumber string) string {
	orderNumber = strings.TrimSpace(orderNumber)
	if orderNumber != "" {
		return "pi-create-" + orderNumber
	}
	if orderID > 0 {
		return "pi-create-order-" + strconv.Itoa(orderID)
	}
	return ""
}

func (g *StripeGateway) CancelPaymentIntent(ctx context.Context, paymentIntentID string) error {
	if !g.IsConfigured() {
		return service.ErrPaymentNotConfigured
	}

	_, err := g.client.V1PaymentIntents.Cancel(ctx, paymentIntentID, nil)
	if err != nil && isStripePaymentIntentAlreadyCanceled(err) {
		return nil
	}
	return err
}

func isStripePaymentIntentAlreadyCanceled(err error) bool {
	var stripeErr *stripe.Error
	if !errors.As(err, &stripeErr) {
		return false
	}
	if stripeErr.PaymentIntent != nil {
		return stripeErr.PaymentIntent.Status == stripe.PaymentIntentStatusCanceled
	}
	if stripeErr.Code == stripe.ErrorCodePaymentIntentUnexpectedState {
		msg := strings.ToLower(stripeErr.Msg)
		return strings.Contains(msg, "status of canceled") || strings.Contains(msg, "already canceled")
	}
	return false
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

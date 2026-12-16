package handler

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/n3xtchen/gin-3at/internal/dto"
	"github.com/n3xtchen/gin-3at/internal/infrastructure/payment"
	"github.com/n3xtchen/gin-3at/internal/service"
)

type PaymentHandler struct {
	PaymentService service.PaymentService
}

func NewPaymentHandler(paymentService service.PaymentService) *PaymentHandler {
	return &PaymentHandler{PaymentService: paymentService}
}

// CreateIntent creates a pending order and Stripe PaymentIntent.
// @Summary Create Stripe PaymentIntent
// @Tags payments
// @Accept json
// @Produce json
// @Param request body dto.CreateOrderReq true "Order details"
// @Success 201 {object} service.CreatePaymentResult "Created PaymentIntent"
// @Failure 400 {object} map[string]string "Invalid request parameters"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 503 {object} map[string]string "Payment gateway not configured"
// @Router /payments/create-intent [post]
func (h *PaymentHandler) CreateIntent(c *gin.Context) {
	userID, ok := currentOrderUserID(c)
	if !ok {
		return
	}

	var req dto.CreateOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderEntity := req.ToEntity()
	orderEntity.BuyerID = userID
	orderEntity.Address.UserID = userID

	result, err := h.PaymentService.CreatePaymentIntent(c.Request.Context(), orderEntity)
	if err != nil {
		writeServiceError(c, err, "Failed to create payment intent")
		return
	}

	c.JSON(http.StatusCreated, result)
}

// Cancel cancels an unpaid order, cancels its PaymentIntent, and restores stock.
// @Summary Cancel order payment
// @Tags payments
// @Produce json
// @Param id path int true "Order ID"
// @Success 200 {object} map[string]string "Order payment canceled"
// @Failure 400 {object} map[string]string "Invalid order ID"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /payments/{id}/cancel [post]
func (h *PaymentHandler) Cancel(c *gin.Context) {
	userID, ok := currentOrderUserID(c)
	if !ok {
		return
	}

	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil || orderID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	if err := h.PaymentService.CancelOrderPayment(c.Request.Context(), userID, orderID); err != nil {
		writeServiceError(c, err, "Failed to cancel payment")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order payment canceled"})
}

// Sync queries Stripe for the latest PaymentIntent status and syncs the order.
// @Summary Sync order payment status
// @Tags payments
// @Produce json
// @Param id path int true "Order ID"
// @Success 200 {object} map[string]string "Order payment synced"
// @Failure 400 {object} map[string]string "Invalid order ID"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /payments/{id}/sync [post]
func (h *PaymentHandler) Sync(c *gin.Context) {
	userID, ok := currentOrderUserID(c)
	if !ok {
		return
	}

	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil || orderID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	if err := h.PaymentService.SyncOrderPayment(c.Request.Context(), userID, orderID); err != nil {
		writeServiceError(c, err, "Failed to sync payment status")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order payment synced"})
}

// Webhook verifies Stripe-Signature and handles payment lifecycle events idempotently.
// @Summary Stripe webhook callback
// @Tags payments
// @Accept json
// @Produce json
// @Success 200 {object} map[string]bool "Webhook received"
// @Failure 400 {object} map[string]string "Invalid signature or payload"
// @Failure 503 {object} map[string]string "Payment gateway not configured"
// @Router /webhooks/stripe [post]
func (h *PaymentHandler) Webhook(c *gin.Context) {
	payload, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read webhook payload"})
		return
	}

	signature := c.GetHeader("Stripe-Signature")
	if err := h.PaymentService.HandleWebhook(c.Request.Context(), payload, signature); err != nil {
		if errors.Is(err, service.ErrPaymentNotConfigured) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, payment.ErrInvalidWebhookSignature) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		var bizErr *service.BizError
		if errors.As(err, &bizErr) {
			c.JSON(bizErr.Code, gin.H{"error": bizErr.Message})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process webhook"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"received": true})
}

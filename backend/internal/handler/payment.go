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

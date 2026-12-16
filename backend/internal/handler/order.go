package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"

	"github.com/n3xtchen/gin-3at/internal/dto"
	"github.com/n3xtchen/gin-3at/internal/service"
)

type OrderHandler struct {
	// You can add fields here if needed, such as a service instance
	OrderService service.OrderService
}

// NewOrderHandler creates a new OrderHandler instance.
func NewOrderHandler(orderService service.OrderService) *OrderHandler {
	return &OrderHandler{
		OrderService: orderService,
	}
}

// List returns orders belonging to the current session user.
// @Summary List current user's orders
// @Tags orders
// @Produce json
// @Success 200 {array} dto.OrderRes "Order list"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} dto.APIResponse "Failed to retrieve orders"
// @Router /orders [get]
func (order *OrderHandler) List(c *gin.Context) {
	userID, ok := currentOrderUserID(c)
	if !ok {
		return
	}

	orders, err := order.OrderService.ListOrdersByBuyerID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.APIResponse{Code: dto.CodeUnknownError, Message: "Failed to retrieve orders"})
		return
	}
	response := make([]dto.OrderRes, 0, len(orders))
	for _, item := range orders {
		response = append(response, dto.ToOrderRes(item))
	}
	c.JSON(http.StatusOK, response)
}

// Detail returns a single order belonging to the current session user.
// @Summary Get order details
// @Tags orders
// @Produce json
// @Param id path int true "Order ID"
// @Success 200 {object} dto.OrderRes "Order details"
// @Failure 400 {object} map[string]string "Invalid order ID"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Order not found"
// @Router /orders/{id} [get]
func (order *OrderHandler) Detail(c *gin.Context) {
	userID, ok := currentOrderUserID(c)
	if !ok {
		return
	}

	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil || orderID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	result, err := order.OrderService.GetOrderDetail(orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}
	if result.BuyerID != userID {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}
	c.JSON(http.StatusOK, dto.ToOrderRes(result))
}

func currentOrderUserID(c *gin.Context) (int, bool) {
	userIDValue, ok := c.Get("userID")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return 0, false
	}
	userID, ok := userIDValue.(int)
	if !ok || userID <= 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return 0, false
	}
	return userID, true
}

// Save handles the creation of a new order.
// @Summary Create a new order
// @Description Create an order with server-side price, schedule, modifier, and stock validation
// @Tags orders
// @Accept json
// @Produce json
// @Param order body dto.CreateOrderReq true "Order details"
// @Success 201 {object} dto.APIResponse "Order created successfully"
// @Failure 400 {object} dto.APIResponse "Invalid request parameters"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /orders [post]
func (order *OrderHandler) Save(c *gin.Context) {

	// validate it, and then call the OrderDao to create the order.
	var orderReq dto.CreateOrderReq
	if err := c.ShouldBindJSON(&orderReq); err != nil {
		c.JSON(http.StatusBadRequest, dto.APIResponse{Code: dto.CodeParamError, Message: err.Error()})
		return
	}

	userIDValue, ok := c.Get("userID")
	if !ok {
		userIDValue = sessions.Default(c).Get("userID")
	}
	if userIDValue == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	userID, ok := userIDValue.(int)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	orderEntity := orderReq.ToEntity()
	orderEntity.Address.UserID = userID
	orderEntity.BuyerID = userID

	err := order.OrderService.CreateOrder(orderEntity)
	if err != nil {
		writeServiceError(c, err, "Failed to create order")
		return
	}
	c.JSON(http.StatusCreated, dto.APIResponse{Code: dto.CodeSuccess, Message: "Order created successfully"})
}

// Quote calculates unified order totals (subtotal, tax, delivery fee, tip, delivery minimum).
// @Summary Quote order totals
// @Description Calculate server-side subtotal, tax, delivery fee, tip, and delivery minimum check
// @Tags orders
// @Accept json
// @Produce json
// @Param request body dto.OrderQuoteReq true "Order quote request"
// @Success 200 {object} dto.OrderQuoteRes "Order quote"
// @Failure 400 {object} map[string]string "Invalid request parameters"
// @Router /orders/quote [post]
func (order *OrderHandler) Quote(c *gin.Context) {
	var req dto.OrderQuoteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := order.OrderService.QuoteOrder(req.ToEntity())
	if err != nil {
		writeServiceError(c, err, "Failed to quote order")
		return
	}

	c.JSON(http.StatusOK, dto.OrderQuoteRes{
		ServiceType:                  result.ServiceType,
		IsDelivery:                   result.IsDelivery,
		FulfillmentMode:              result.FulfillmentMode,
		ScheduledAt:                  result.ScheduledAt,
		SubtotalCents:                result.SubtotalCents,
		TaxCents:                     result.TaxCents,
		DeliveryFeeCents:             result.DeliveryFeeCents,
		TipCents:                     result.TipCents,
		TotalCents:                   result.TotalCents,
		MinDeliverySubtotalCents:     result.MinDeliverySubtotalCents,
		MeetsDeliveryMinimum:         result.MeetsDeliveryMinimum,
		AmountToDeliveryMinimumCents: result.AmountToDeliveryMinimumCents,
	})
}

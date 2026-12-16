package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/n3xtchen/gin-3at/internal/dto"
	"github.com/n3xtchen/gin-3at/internal/service"
)

type CartHandler struct {
	CartService service.CartService
}

func NewCartHandler(cartService service.CartService) *CartHandler {
	return &CartHandler{CartService: cartService}
}

// List returns the current user's cart with fulfillment availability.
// @Summary List cart items
// @Tags carts
// @Produce json
// @Param fulfillment_mode query string false "Fulfillment mode (asap or schedule)"
// @Param scheduled_at query string false "Scheduled time in RFC3339"
// @Success 200 {object} dto.CartRes "Cart"
// @Failure 400 {object} map[string]string "Invalid scheduled_at format"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /carts/list [get]
func (handler *CartHandler) List(c *gin.Context) {
	userID := c.GetInt("userID")
	mode := strings.TrimSpace(c.Query("fulfillment_mode"))
	var scheduledAt *time.Time
	if raw := strings.TrimSpace(c.Query("scheduled_at")); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid scheduled_at format, expected RFC3339"})
			return
		}
		scheduledAt = &parsed
	}
	items, err := handler.CartService.ListWithAvailability(userID, mode, scheduledAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve cart"})
		return
	}
	c.JSON(http.StatusOK, dto.ToCartRes(items))
}

// Add adds or increments a cart item.
// @Summary Add item to cart
// @Tags carts
// @Accept json
// @Produce json
// @Param request body dto.AddCartItemReq true "Cart item details"
// @Success 201 {object} dto.CartItemRes "Added cart item"
// @Failure 400 {object} map[string]string "Invalid request parameters"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /carts/create [post]
func (handler *CartHandler) Add(c *gin.Context) {
	var request dto.AddCartItemReq
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item, err := handler.CartService.Add(c.GetInt("userID"), service.AddCartItemInput{
		VariantID:           request.VariantID,
		Quantity:            request.Quantity,
		SelectedModifiers:   request.SelectedModifiers,
		SpecialInstructions: request.SpecialInstructions,
	})
	if err != nil {
		writeServiceError(c, err, "Failed to add cart item")
		return
	}
	c.JSON(http.StatusCreated, dto.ToCartItemRes(item))
}

// Update updates a cart item's quantity.
// @Summary Update cart item quantity
// @Tags carts
// @Accept json
// @Produce json
// @Param request body dto.UpdateCartItemReq true "Update cart item request"
// @Success 200 {object} dto.CartItemRes "Updated cart item"
// @Failure 400 {object} map[string]string "Invalid request parameters"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /carts/update [post]
func (handler *CartHandler) Update(c *gin.Context) {
	var request dto.UpdateCartItemReq
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item, err := handler.CartService.Update(c.GetInt("userID"), request.ItemID, request.Quantity)
	if err != nil {
		writeServiceError(c, err, "Failed to update cart item")
		return
	}
	c.JSON(http.StatusOK, dto.ToCartItemRes(item))
}

// Delete removes a cart item.
// @Summary Delete cart item
// @Tags carts
// @Accept json
// @Produce json
// @Param request body dto.DeleteCartItemReq true "Delete cart item request"
// @Success 200 {object} map[string]string "Cart item deleted"
// @Failure 400 {object} map[string]string "Invalid request parameters"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /carts/delete [post]
func (handler *CartHandler) Delete(c *gin.Context) {
	var request dto.DeleteCartItemReq
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := handler.CartService.Delete(c.GetInt("userID"), request.ItemID); err != nil {
		writeServiceError(c, err, "Failed to delete cart item")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Cart item deleted"})
}

// Clear removes all cart items for the current user.
// @Summary Clear cart
// @Tags carts
// @Produce json
// @Success 200 {object} map[string]string "Cart cleared"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /carts/clear [post]
func (handler *CartHandler) Clear(c *gin.Context) {
	if err := handler.CartService.Clear(c.GetInt("userID")); err != nil {
		writeServiceError(c, err, "Failed to clear cart")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Cart cleared"})
}

func writeServiceError(c *gin.Context, err error, fallback string) {
	var businessError *service.BizError
	if errors.As(err, &businessError) {
		c.JSON(businessError.Code, gin.H{"error": businessError.Message})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": fallback})
}

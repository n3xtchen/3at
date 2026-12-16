package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/n3xtchen/gin-3at/internal/service"
)

type StoreHandler struct {
	StoreService service.StoreService
}

func NewStoreHandler(storeService service.StoreService) *StoreHandler {
	return &StoreHandler{StoreService: storeService}
}

// GetInfo returns store metadata, open status, hours, lunch window, and fee settings.
// @Summary Get store info
// @Tags store
// @Produce json
// @Success 200 {object} service.StoreInfo "Store info"
// @Failure 500 {object} map[string]string "Failed to retrieve store info"
// @Router /store/info [get]
func (h *StoreHandler) GetInfo(c *gin.Context) {
	if h.StoreService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Store service unavailable"})
		return
	}
	info, err := h.StoreService.GetStoreInfo()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve store info"})
		return
	}
	c.JSON(http.StatusOK, info)
}

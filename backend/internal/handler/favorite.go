package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/n3xtchen/gin-3at/internal/dto"
	"github.com/n3xtchen/gin-3at/internal/service"
)

type FavoriteHandler struct {
	FavoriteService service.FavoriteService
}

func NewFavoriteHandler(favoriteService service.FavoriteService) *FavoriteHandler {
	return &FavoriteHandler{FavoriteService: favoriteService}
}

// List returns the current authenticated user's favorites.
// @Summary List favorites
// @Tags favorites
// @Produce json
// @Success 200 {object} dto.FavoriteListRes "Favorite list"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /favorites/list [get]
func (handler *FavoriteHandler) List(c *gin.Context) {
	favorites, err := handler.FavoriteService.List(c.GetInt("userID"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve favorites"})
		return
	}
	c.JSON(http.StatusOK, dto.ToFavoriteListRes(favorites))
}

// Add adds a product to the current user's favorites (idempotent).
// @Summary Add favorite
// @Tags favorites
// @Accept json
// @Produce json
// @Param request body dto.FavoriteReq true "Favorite request"
// @Success 201 {object} dto.FavoriteItemRes "Added favorite"
// @Failure 400 {object} map[string]string "Invalid request parameters"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /favorites/create [post]
func (handler *FavoriteHandler) Add(c *gin.Context) {
	var request dto.FavoriteReq
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	favorite, err := handler.FavoriteService.Add(c.GetInt("userID"), request.ProductID)
	if err != nil {
		writeServiceError(c, err, "Failed to add favorite")
		return
	}
	c.JSON(http.StatusCreated, dto.ToFavoriteItemRes(favorite))
}

// Delete removes a product from the current user's favorites.
// @Summary Remove favorite
// @Tags favorites
// @Accept json
// @Produce json
// @Param request body dto.FavoriteReq true "Favorite request"
// @Success 200 {object} map[string]string "Favorite deleted"
// @Failure 400 {object} map[string]string "Invalid request parameters"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /favorites/delete [post]
func (handler *FavoriteHandler) Delete(c *gin.Context) {
	var request dto.FavoriteReq
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := handler.FavoriteService.Delete(c.GetInt("userID"), request.ProductID); err != nil {
		writeServiceError(c, err, "Failed to delete favorite")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Favorite deleted"})
}

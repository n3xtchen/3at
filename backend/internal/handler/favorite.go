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

func (handler *FavoriteHandler) List(c *gin.Context) {
	favorites, err := handler.FavoriteService.List(c.GetInt("userID"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve favorites"})
		return
	}
	c.JSON(http.StatusOK, dto.ToFavoriteListRes(favorites))
}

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

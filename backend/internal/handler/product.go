package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/n3xtchen/gin-3at/internal/dto"
	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	"github.com/n3xtchen/gin-3at/internal/service"
)

type ProductHandler struct {
	ProductService service.ProductService
}

func NewProductHandler(productService service.ProductService) *ProductHandler {
	return &ProductHandler{
		ProductService: productService,
	}
}

func (h *ProductHandler) GetProductByID(c *gin.Context) {
	productReq := &dto.ProductReq{}
	if err := c.ShouldBindUri(&productReq); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request parameters"})
		return
	}

	product, err := h.ProductService.GetProductByID(productReq.ProductID)
	if err != nil {
		c.JSON(404, gin.H{"error": "Product not found"})
		return
	}

	lang := c.Query("lang")
	c.JSON(200, dto.ToProductRes(product, lang))
}

func (h *ProductHandler) GetAllProducts(c *gin.Context) {
	lang := c.Query("lang")
	var (
		products []*e.Product
		err      error
	)
	if catIDStr := c.Query("category_id"); catIDStr != "" {
		catID, parseErr := strconv.Atoi(catIDStr)
		if parseErr != nil || catID <= 0 {
			c.JSON(400, gin.H{"error": "Invalid category_id"})
			return
		}
		products, err = h.ProductService.GetProductsByCategoryID(catID)
	} else {
		products, err = h.ProductService.GetAllProducts()
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve products"})
		return
	}

	productResList := make([]dto.ProductRes, 0, len(products))
	for _, product := range products {
		productResList = append(productResList, dto.ToProductRes(product, lang))
	}

	c.JSON(200, productResList)
}

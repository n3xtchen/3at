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

// GetProductByID returns a single product with variants and modifier groups.
// @Summary Get product by ID
// @Tags products
// @Produce json
// @Param id path int true "Product ID"
// @Param lang query string false "Language code (e.g. zh)"
// @Success 200 {object} dto.ProductRes "Product"
// @Failure 400 {object} map[string]string "Invalid request parameters"
// @Failure 404 {object} map[string]string "Product not found"
// @Router /products/{id} [get]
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

// GetAllProducts returns all products or filters by category_id.
// @Summary List products
// @Tags products
// @Produce json
// @Param category_id query int false "Filter by category ID"
// @Param lang query string false "Language code (e.g. zh)"
// @Success 200 {array} dto.ProductRes "Product list"
// @Failure 400 {object} map[string]string "Invalid category_id"
// @Failure 500 {object} map[string]string "Failed to retrieve products"
// @Router /products [get]
// @Router /product/list [get]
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

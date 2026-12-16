package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/n3xtchen/gin-3at/internal/dto"
	"github.com/n3xtchen/gin-3at/internal/service"
)

type CategoryHandler struct {
	CategoryService service.CategoryService
}

func NewCategoryHandler(categoryService service.CategoryService) *CategoryHandler {
	return &CategoryHandler{
		CategoryService: categoryService,
	}
}

// GetCategoryByID returns a single category by ID.
// @Summary Get category by ID
// @Tags categories
// @Produce json
// @Param id path int true "Category ID"
// @Param lang query string false "Language code (e.g. zh)"
// @Success 200 {object} dto.CategoryRes "Category"
// @Failure 400 {object} map[string]string "Invalid request parameters"
// @Failure 404 {object} map[string]interface{} "Category not found"
// @Router /categories/{id} [get]
func (h *CategoryHandler) GetCategoryByID(c *gin.Context) {
	cateReq := &dto.CategoryReq{}
	if err := c.ShouldBindUri(&cateReq); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request parameters"})
		return
	}

	category, err := h.CategoryService.GetCategoryByID(cateReq.CategoryID)
	if err != nil {
		c.JSON(404, gin.H{"error": cateReq.CategoryID})
		return
	}

	lang := c.Query("lang")
	c.JSON(200, dto.ToCategoryRes(category, lang))
}

// GetAllCategories returns all active categories.
// @Summary List categories
// @Tags categories
// @Produce json
// @Param lang query string false "Language code (e.g. zh)"
// @Success 200 {array} dto.CategoryRes "Category list"
// @Failure 500 {object} map[string]string "Failed to retrieve categories"
// @Router /categories [get]
// @Router /category/list [get]
func (h *CategoryHandler) GetAllCategories(c *gin.Context) {
	categories, err := h.CategoryService.GetAllCategories()
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve categories"})
		return
	}

	lang := c.Query("lang")
	categoryResponses := make([]dto.CategoryRes, 0, len(categories))
	for _, category := range categories {
		categoryResponses = append(categoryResponses, dto.ToCategoryRes(category, lang))
	}

	c.JSON(200, categoryResponses)
}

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

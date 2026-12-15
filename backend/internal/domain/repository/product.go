package repository

import (
	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

// ProductRepository defines the methods for interacting with product data.
type ProductRepository interface {
	FindByID(productID int) (*e.Product, error)
	FindByItemCode(itemCode string) (*e.Product, error)
	List() ([]*e.Product, error)
	ListByCategoryID(categoryID int) ([]*e.Product, error)
	FindVariantByID(variantID int) (*e.ProductVariant, error)
	ListSchedules() (map[string]e.StoreSchedule, error)
	Save(product *e.Product) error
	Update(product *e.Product) error
	Delete(productID int) error
}

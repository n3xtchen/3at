package service

import (
	"time"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	repo "github.com/n3xtchen/gin-3at/internal/domain/repository"
)

// ProductService defines the methods for product-related operations.
type ProductService interface {
	GetProductByID(productID int) (*e.Product, error)
	GetProductByItemCode(itemCode string) (*e.Product, error)
	GetAllProducts() ([]*e.Product, error)
	GetProductsByCategoryID(categoryID int) ([]*e.Product, error)
	CreateProduct(product *e.Product) error
	UpdateProduct(product *e.Product) error
	DeleteProduct(productID int) error
}

// ProductServiceImp implements the ProductService interface.
type ProductServiceImp struct {
	ProductRepo repo.ProductRepository
	NowFunc     func() time.Time
}

func NewProductService(productRepo repo.ProductRepository) ProductService {
	return &ProductServiceImp{
		ProductRepo: productRepo,
		NowFunc:     time.Now,
	}
}

func (s *ProductServiceImp) now() time.Time {
	if s.NowFunc != nil {
		return s.NowFunc()
	}
	return time.Now()
}

func (s *ProductServiceImp) enrichAvailability(products []*e.Product) error {
	if len(products) == 0 {
		return nil
	}
	schedules, err := s.ProductRepo.ListSchedules()
	if err != nil {
		return err
	}
	now := s.now()
	for _, p := range products {
		for i := range p.Variants {
			orderable, reason := ComputeVariantAvailability(p.IsAvailable, &p.Variants[i], now, schedules)
			p.Variants[i].IsOrderable = orderable
			p.Variants[i].UnavailableReason = reason
		}
	}
	return nil
}

func (s *ProductServiceImp) GetProductByID(productID int) (*e.Product, error) {
	p, err := s.ProductRepo.FindByID(productID)
	if err != nil {
		return nil, err
	}
	if err := s.enrichAvailability([]*e.Product{p}); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *ProductServiceImp) GetProductByItemCode(itemCode string) (*e.Product, error) {
	p, err := s.ProductRepo.FindByItemCode(itemCode)
	if err != nil {
		return nil, err
	}
	if err := s.enrichAvailability([]*e.Product{p}); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *ProductServiceImp) GetAllProducts() ([]*e.Product, error) {
	products, err := s.ProductRepo.List()
	if err != nil {
		return nil, err
	}
	if err := s.enrichAvailability(products); err != nil {
		return nil, err
	}
	return products, nil
}

func (s *ProductServiceImp) GetProductsByCategoryID(categoryID int) ([]*e.Product, error) {
	products, err := s.ProductRepo.ListByCategoryID(categoryID)
	if err != nil {
		return nil, err
	}
	if err := s.enrichAvailability(products); err != nil {
		return nil, err
	}
	return products, nil
}

func (s *ProductServiceImp) CreateProduct(product *e.Product) error {
	return s.ProductRepo.Save(product)
}

func (s *ProductServiceImp) UpdateProduct(product *e.Product) error {
	return s.ProductRepo.Update(product)
}

func (s *ProductServiceImp) DeleteProduct(productID int) error {
	return s.ProductRepo.Delete(productID)
}

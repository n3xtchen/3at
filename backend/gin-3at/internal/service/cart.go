package service

import (
	"errors"

	"gorm.io/gorm"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	repo "github.com/n3xtchen/gin-3at/internal/domain/repository"
)

type CartService interface {
	List(userID int) ([]*e.CartItem, error)
	Add(userID, productID, quantity int) (*e.CartItem, error)
	Update(userID, itemID, quantity int) (*e.CartItem, error)
	Delete(userID, itemID int) error
}

type CartServiceImp struct {
	cartRepo    repo.CartRepository
	productRepo repo.ProductRepository
}

func NewCartService(cartRepo repo.CartRepository, productRepo repo.ProductRepository) CartService {
	return &CartServiceImp{cartRepo: cartRepo, productRepo: productRepo}
}

func (service *CartServiceImp) List(userID int) ([]*e.CartItem, error) {
	return service.cartRepo.ListByUserID(userID)
}

func (service *CartServiceImp) Add(userID, productID, quantity int) (*e.CartItem, error) {
	if quantity <= 0 {
		return nil, ErrInvalidQuantity
	}
	product, err := service.productRepo.FindByID(productID)
	if err != nil || product.ID == 0 {
		return nil, ErrProductNotFound
	}

	existing, err := service.cartRepo.FindByUserIDAndProductID(userID, productID)
	if err == nil {
		quantity += existing.Quantity
		if quantity > product.Stock {
			return nil, ErrInsufficientStock
		}
		if err := service.cartRepo.UpdateQuantity(existing.ID, userID, quantity); err != nil {
			return nil, err
		}
		existing.Quantity = quantity
		existing.Product = *product
		return existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if quantity > product.Stock {
		return nil, ErrInsufficientStock
	}

	item := &e.CartItem{UserID: userID, ProductID: productID, Quantity: quantity, Product: *product}
	if err := service.cartRepo.Save(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (service *CartServiceImp) Update(userID, itemID, quantity int) (*e.CartItem, error) {
	if quantity <= 0 {
		return nil, ErrInvalidQuantity
	}
	item, err := service.cartRepo.FindByIDAndUserID(itemID, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrItemNotFound
	}
	if err != nil {
		return nil, err
	}
	if quantity > item.Product.Stock {
		return nil, ErrInsufficientStock
	}
	if err := service.cartRepo.UpdateQuantity(itemID, userID, quantity); err != nil {
		return nil, err
	}
	item.Quantity = quantity
	return item, nil
}

func (service *CartServiceImp) Delete(userID, itemID int) error {
	err := service.cartRepo.Delete(itemID, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrItemNotFound
	}
	return err
}

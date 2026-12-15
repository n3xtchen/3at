package service

import (
	"errors"

	"gorm.io/gorm"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	repo "github.com/n3xtchen/gin-3at/internal/domain/repository"
)

type AddCartItemInput struct {
	VariantID           int
	Quantity            int
	SelectedModifiers   []e.CartModifierSelection
	SpecialInstructions string
}

type CartService interface {
	List(userID int) ([]*e.CartItem, error)
	Add(userID int, input AddCartItemInput) (*e.CartItem, error)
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

func (s *CartServiceImp) List(userID int) ([]*e.CartItem, error) {
	return s.cartRepo.ListByUserID(userID)
}

func (s *CartServiceImp) Add(userID int, input AddCartItemInput) (*e.CartItem, error) {
	if input.Quantity <= 0 {
		return nil, ErrInvalidQuantity
	}
	if input.VariantID <= 0 {
		return nil, ErrVariantNotFound
	}

	variant, err := s.productRepo.FindVariantByID(input.VariantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVariantNotFound
		}
		return nil, err
	}
	if variant.Product == nil || !variant.Product.IsAvailable || !variant.IsAvailable {
		return nil, ErrProductUnavailable
	}

	_, canonicalMods, _, err := ValidateAndResolveModifiers(variant.ModifierGroups, input.SelectedModifiers)
	if err != nil {
		return nil, err
	}

	optionsHash, dedupedMods, normalizedNote := ComputeOptionsHash(canonicalMods, input.SpecialInstructions)

	existingQty := 0
	existing, err := s.cartRepo.FindByUserVariantHash(userID, input.VariantID, optionsHash)
	if err == nil {
		existingQty = existing.Quantity
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	totalQty := existingQty + input.Quantity
	if variant.Stock != nil && totalQty > *variant.Stock {
		return nil, ErrInsufficientStock
	}

	item := &e.CartItem{
		UserID:              userID,
		VariantID:           input.VariantID,
		Variant:             *variant,
		OptionsHash:         optionsHash,
		SelectedModifiers:   dedupedMods,
		SpecialInstructions: normalizedNote,
		Quantity:            input.Quantity,
	}
	if err := s.cartRepo.Upsert(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *CartServiceImp) Update(userID, itemID, quantity int) (*e.CartItem, error) {
	if quantity <= 0 {
		return nil, ErrInvalidQuantity
	}
	item, err := s.cartRepo.FindByIDAndUserID(itemID, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrItemNotFound
	}
	if err != nil {
		return nil, err
	}
	if item.Variant.Stock != nil && quantity > *item.Variant.Stock {
		return nil, ErrInsufficientStock
	}
	if err := s.cartRepo.UpdateQuantity(itemID, userID, quantity); err != nil {
		return nil, err
	}
	item.Quantity = quantity
	return item, nil
}

func (s *CartServiceImp) Delete(userID, itemID int) error {
	err := s.cartRepo.Delete(itemID, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrItemNotFound
	}
	return err
}

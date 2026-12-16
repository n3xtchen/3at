package service

import (
	"errors"
	"strings"
	"time"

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
	ListWithAvailability(userID int, fulfillmentMode string, scheduledAt *time.Time) ([]*e.CartItem, error)
	Add(userID int, input AddCartItemInput) (*e.CartItem, error)
	Update(userID, itemID, quantity int) (*e.CartItem, error)
	Delete(userID, itemID int) error
	Clear(userID int) error
}

type CartServiceImp struct {
	cartRepo    repo.CartRepository
	productRepo repo.ProductRepository
	NowFunc     func() time.Time
}

func NewCartService(cartRepo repo.CartRepository, productRepo repo.ProductRepository) CartService {
	return &CartServiceImp{cartRepo: cartRepo, productRepo: productRepo, NowFunc: time.Now}
}

func (s *CartServiceImp) List(userID int) ([]*e.CartItem, error) {
	return s.ListWithAvailability(userID, "asap", nil)
}

func (s *CartServiceImp) ListWithAvailability(userID int, fulfillmentMode string, scheduledAt *time.Time) ([]*e.CartItem, error) {
	items, err := s.cartRepo.ListByUserID(userID)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return items, nil
	}

	schedules, err := s.productRepo.ListSchedules()
	if err != nil {
		return nil, err
	}

	nowFn := s.NowFunc
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn()

	mode := strings.ToLower(strings.TrimSpace(fulfillmentMode))
	if mode != "schedule" {
		mode = "asap"
	}

	for _, item := range items {
		productAvailable := item.Variant.Product == nil || item.Variant.Product.IsAvailable
		if !productAvailable || !item.Variant.IsAvailable {
			item.IsOrderable = false
			item.UnavailableReason = "SOLD_OUT"
			continue
		}
		if item.Variant.Stock != nil && *item.Variant.Stock < item.Quantity {
			item.IsOrderable = false
			item.UnavailableReason = "OUT_OF_STOCK"
			continue
		}
		if mode == "schedule" {
			if scheduledAt == nil {
				if item.Variant.ScheduleKey != nil && *item.Variant.ScheduleKey != "" {
					item.IsOrderable = false
					item.UnavailableReason = "SCHEDULE_TIME_REQUIRED"
					continue
				}
			} else if !IsWithinSchedule(*scheduledAt, item.Variant.ScheduleKey, schedules) {
				item.IsOrderable = false
				if item.Variant.ScheduleKey != nil && *item.Variant.ScheduleKey == "lunch_window" {
					item.UnavailableReason = "LUNCH_ONLY"
				} else {
					item.UnavailableReason = "OUTSIDE_SCHEDULE"
				}
				continue
			}
		} else {
			if !IsWithinSchedule(now, item.Variant.ScheduleKey, schedules) {
				item.IsOrderable = false
				if item.Variant.ScheduleKey != nil && *item.Variant.ScheduleKey == "lunch_window" {
					item.UnavailableReason = "LUNCH_ONLY"
				} else {
					item.UnavailableReason = "OUTSIDE_SCHEDULE"
				}
				continue
			}
		}
		item.IsOrderable = true
		item.UnavailableReason = ""
	}
	return items, nil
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
		IsOrderable:         true,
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
	item.IsOrderable = true
	return item, nil
}

func (s *CartServiceImp) Delete(userID, itemID int) error {
	err := s.cartRepo.Delete(itemID, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrItemNotFound
	}
	return err
}

func (s *CartServiceImp) Clear(userID int) error {
	return s.cartRepo.ClearByUserID(userID)
}

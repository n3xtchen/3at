package repository

import e "github.com/n3xtchen/gin-3at/internal/domain/entity"

type CartRepository interface {
	ListByUserID(userID int) ([]*e.CartItem, error)
	FindByIDAndUserID(itemID, userID int) (*e.CartItem, error)
	FindByUserVariantHash(userID, variantID int, optionsHash string) (*e.CartItem, error)
	Upsert(item *e.CartItem) error
	UpdateQuantity(itemID, userID, quantity int) error
	Delete(itemID, userID int) error
	ClearByUserID(userID int) error
}

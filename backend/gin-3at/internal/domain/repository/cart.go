package repository

import e "github.com/n3xtchen/gin-3at/internal/domain/entity"

type CartRepository interface {
	ListByUserID(userID int) ([]*e.CartItem, error)
	FindByIDAndUserID(itemID, userID int) (*e.CartItem, error)
	FindByUserIDAndProductID(userID, productID int) (*e.CartItem, error)
	Save(item *e.CartItem) error
	UpdateQuantity(itemID, userID, quantity int) error
	Delete(itemID, userID int) error
}

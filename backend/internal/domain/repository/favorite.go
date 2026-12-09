package repository

import e "github.com/n3xtchen/gin-3at/internal/domain/entity"

type FavoriteRepository interface {
	ListByUserID(userID int) ([]*e.Favorite, error)
	FindByUserIDAndProductID(userID, productID int) (*e.Favorite, error)
	Save(favorite *e.Favorite) error
	DeleteByProductID(userID, productID int) error
}

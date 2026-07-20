package service

import (
	"errors"

	"gorm.io/gorm"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	repo "github.com/n3xtchen/gin-3at/internal/domain/repository"
)

type FavoriteService interface {
	List(userID int) ([]*e.Favorite, error)
	Add(userID, productID int) (*e.Favorite, error)
	Delete(userID, productID int) error
}

type FavoriteServiceImp struct {
	favoriteRepo repo.FavoriteRepository
	productRepo  repo.ProductRepository
}

func NewFavoriteService(favoriteRepo repo.FavoriteRepository, productRepo repo.ProductRepository) FavoriteService {
	return &FavoriteServiceImp{favoriteRepo: favoriteRepo, productRepo: productRepo}
}

func (service *FavoriteServiceImp) List(userID int) ([]*e.Favorite, error) {
	return service.favoriteRepo.ListByUserID(userID)
}

func (service *FavoriteServiceImp) Add(userID, productID int) (*e.Favorite, error) {
	product, err := service.productRepo.FindByID(productID)
	if err != nil || product.ID == 0 {
		return nil, ErrProductNotFound
	}

	existing, err := service.favoriteRepo.FindByUserIDAndProductID(userID, productID)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	favorite := &e.Favorite{UserID: userID, ProductID: productID, Product: *product}
	if err := service.favoriteRepo.Save(favorite); err != nil {
		return nil, err
	}
	return favorite, nil
}

func (service *FavoriteServiceImp) Delete(userID, productID int) error {
	err := service.favoriteRepo.DeleteByProductID(userID, productID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrItemNotFound
	}
	return err
}

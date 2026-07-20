package dto

import e "github.com/n3xtchen/gin-3at/internal/domain/entity"

type FavoriteReq struct {
	ProductID int `json:"product_id" binding:"required,gt=0"`
}

type FavoriteItemRes struct {
	ID          int     `json:"id"`
	FavoriteID  int     `json:"favorite_id"`
	ProductID   int     `json:"product_id"`
	BossID      int     `json:"boss_id"`
	Name        string  `json:"name"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImagePath   string  `json:"img_path"`
	CategoryID  int     `json:"category_id"`
	Category    struct {
		ID           int    `json:"id"`
		CategoryName string `json:"category_name"`
	} `json:"category"`
}

type FavoriteListRes struct {
	Items []FavoriteItemRes `json:"items"`
	Total int               `json:"total"`
}

func ToFavoriteItemRes(favorite *e.Favorite) FavoriteItemRes {
	response := FavoriteItemRes{
		ID:          favorite.ProductID,
		FavoriteID:  favorite.ID,
		ProductID:   favorite.ProductID,
		Name:        favorite.Product.Name,
		Title:       favorite.Product.Name,
		Description: favorite.Product.Description,
		Price:       favorite.Product.Price,
		ImagePath:   favorite.Product.ImageURL,
		CategoryID:  favorite.Product.CategoryID,
	}
	response.Category.ID = favorite.Product.Category.ID
	response.Category.CategoryName = favorite.Product.Category.Name
	return response
}

func ToFavoriteListRes(favorites []*e.Favorite) FavoriteListRes {
	response := FavoriteListRes{Items: make([]FavoriteItemRes, 0, len(favorites)), Total: len(favorites)}
	for _, favorite := range favorites {
		response.Items = append(response.Items, ToFavoriteItemRes(favorite))
	}
	return response
}

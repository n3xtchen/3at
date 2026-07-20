package dto

import e "github.com/n3xtchen/gin-3at/internal/domain/entity"

type AddCartItemReq struct {
	ProductID int `json:"product_id" binding:"required,gt=0"`
	Quantity  int `json:"quantity" binding:"required,gt=0"`
}

type UpdateCartItemReq struct {
	ItemID   int `json:"item_id" binding:"required,gt=0"`
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

type DeleteCartItemReq struct {
	ItemID int `json:"item_id" binding:"required,gt=0"`
}

type CartItemRes struct {
	ID        int     `json:"id"`
	ProductID int     `json:"product_id"`
	Name      string  `json:"name"`
	Title     string  `json:"title"`
	ImagePath string  `json:"img_path"`
	Price     float64 `json:"price"`
	Quantity  int     `json:"num"`
	Subtotal  float64 `json:"subtotal"`
}

type CartRes struct {
	Items         []CartItemRes `json:"items"`
	TotalQuantity int           `json:"total_quantity"`
	TotalAmount   float64       `json:"total_amount"`
}

func ToCartItemRes(item *e.CartItem) CartItemRes {
	return CartItemRes{
		ID:        item.ID,
		ProductID: item.ProductID,
		Name:      item.Product.Name,
		Title:     item.Product.Name,
		ImagePath: item.Product.ImageURL,
		Price:     item.Product.Price,
		Quantity:  item.Quantity,
		Subtotal:  item.Product.Price * float64(item.Quantity),
	}
}

func ToCartRes(items []*e.CartItem) CartRes {
	response := CartRes{Items: make([]CartItemRes, 0, len(items))}
	for _, item := range items {
		itemResponse := ToCartItemRes(item)
		response.Items = append(response.Items, itemResponse)
		response.TotalQuantity += item.Quantity
		response.TotalAmount += itemResponse.Subtotal
	}
	return response
}

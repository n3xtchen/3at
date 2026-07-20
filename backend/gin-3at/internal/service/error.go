package service

import "net/http"

var (
	ErrInvalidQuantity   = &BizError{Code: http.StatusBadRequest, Message: "Quantity must be greater than zero"}
	ErrInsufficientStock = &BizError{Code: http.StatusBadRequest, Message: "Insufficient product stock"}
	ErrProductNotFound   = &BizError{Code: http.StatusNotFound, Message: "Product not found"}
	ErrItemNotFound      = &BizError{Code: http.StatusNotFound, Message: "Item not found"}
)

type BizError struct {
	Code    int
	Message string
}

func (e *BizError) Error() string {
	return e.Message
}

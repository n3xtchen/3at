package service

import "net/http"

var (
	ErrInvalidQuantity   = &BizError{Code: http.StatusBadRequest, Message: "Quantity must be greater than zero"}
	ErrInsufficientStock = &BizError{Code: http.StatusBadRequest, Message: "Insufficient product stock"}
	ErrProductNotFound   = &BizError{Code: http.StatusNotFound, Message: "Product not found"}
	ErrItemNotFound      = &BizError{Code: http.StatusNotFound, Message: "Item not found"}
	ErrInvalidOrder        = &BizError{Code: http.StatusBadRequest, Message: "Order must contain at least one valid item"}
	ErrPaymentNotConfigured = &BizError{Code: http.StatusServiceUnavailable, Message: "Online payment service is not configured"}
	ErrOrderNotFound       = &BizError{Code: http.StatusNotFound, Message: "Order not found"}
	ErrOrderStateInvalid   = &BizError{Code: http.StatusBadRequest, Message: "Order cannot be modified in its current status"}
)

type BizError struct {
	Code    int
	Message string
}

func (e *BizError) Error() string {
	return e.Message
}

package service

import "net/http"

var (
	ErrInvalidQuantity      = &BizError{Code: http.StatusBadRequest, Message: "Quantity must be greater than zero"}
	ErrInsufficientStock    = &BizError{Code: http.StatusBadRequest, Message: "Insufficient product stock"}
	ErrProductNotFound      = &BizError{Code: http.StatusNotFound, Message: "Product not found"}
	ErrVariantNotFound      = &BizError{Code: http.StatusNotFound, Message: "Product variant not found"}
	ErrProductUnavailable   = &BizError{Code: http.StatusBadRequest, Message: "Product or variant is currently unavailable"}
	ErrOutsideSchedule      = &BizError{Code: http.StatusBadRequest, Message: "Item is not available during the current hours"}
	ErrStoreClosed          = &BizError{Code: http.StatusBadRequest, Message: "Store is currently closed; please schedule your order"}
	ErrInvalidModifiers     = &BizError{Code: http.StatusBadRequest, Message: "Invalid modifier selection"}
	ErrMinimumOrderNotMet   = &BizError{Code: http.StatusBadRequest, Message: "Delivery order subtotal does not meet minimum requirement"}
	ErrItemNotFound         = &BizError{Code: http.StatusNotFound, Message: "Item not found"}
	ErrInvalidOrder            = &BizError{Code: http.StatusBadRequest, Message: "Order must contain at least one valid item"}
	ErrInvalidPhone            = &BizError{Code: http.StatusBadRequest, Message: "Please enter a valid 10-digit US phone number"}
	ErrDeliveryAddressRequired = &BizError{Code: http.StatusBadRequest, Message: "Delivery address is required for delivery orders"}
	ErrInvalidScheduleTime     = &BizError{Code: http.StatusBadRequest, Message: "Scheduled time is required and must be within store hours (15 min to 7 days ahead)"}
	ErrPaymentNotConfigured    = &BizError{Code: http.StatusServiceUnavailable, Message: "Online payment service is not configured"}
	ErrOrderNotFound        = &BizError{Code: http.StatusNotFound, Message: "Order not found"}
	ErrOrderStateInvalid    = &BizError{Code: http.StatusBadRequest, Message: "Order cannot be modified in its current status"}
)

type BizError struct {
	Code    int
	Message string
}

func (e *BizError) Error() string {
	return e.Message
}

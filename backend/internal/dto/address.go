package dto

import (
	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

// CreateAddressReq represents customer contact info (and street address for delivery orders).
type CreateAddressReq struct {
	Name    string `json:"name" binding:"required,max=64"`  // Customer name
	Phone   string `json:"phone" binding:"required,max=32"` // US 10-digit phone number
	Address string `json:"address" binding:"max=255"`       // Required for delivery, optional for pickup
}

func (c CreateAddressReq) ToEntity() e.Address {
	return e.Address{
		Name:    c.Name,
		Phone:   c.Phone,
		Address: c.Address,
	}
}

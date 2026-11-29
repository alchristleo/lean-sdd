package stockroom

import "errors"

var (
	ErrWarehouseNotFound = errors.New("warehouse not found")
	ErrItemNotFound      = errors.New("item not found")
	ErrWarehouseFull     = errors.New("warehouse is full")
	ErrWarehouseInUse    = errors.New("warehouse still holds items")
	ErrInvalid           = errors.New("invalid input")
)

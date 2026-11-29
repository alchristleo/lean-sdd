package stockroom

import "time"

// Warehouse is a physical place where stock is kept.
type Warehouse struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Capacity int    `json:"capacity"`
}

// Item is a stocked product held in one warehouse.
type Item struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Warehouse string    `json:"warehouse"`
	Qty       int       `json:"qty"`
	Tags      []string  `json:"tags,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

// WarehouseTotal is the stock summary of one warehouse.
type WarehouseTotal struct {
	Warehouse string `json:"warehouse"`
	Items     int    `json:"items"`
	Units     int    `json:"units"`
	Capacity  int    `json:"capacity"`
}

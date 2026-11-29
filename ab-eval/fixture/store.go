package stockroom

// Store is the persistence boundary. Implementations must be safe for
// concurrent use.
type Store interface {
	PutWarehouse(w Warehouse) error
	GetWarehouse(code string) (Warehouse, error)
	ListWarehouses() ([]Warehouse, error)
	DeleteWarehouse(code string) error

	PutItem(it Item) error
	GetItem(id string) (Item, error)
	ListItems(warehouse string) ([]Item, error)
	DeleteItem(id string) error
}

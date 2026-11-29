package stockroom

import "time"

// Service holds the stock rules on top of a Store.
type Service struct {
	store Store
	now   func() time.Time
}

// NewService returns a Service. A nil clock means time.Now.
func NewService(store Store, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{store: store, now: now}
}

// AddItem stores an item after checking the warehouse has room for it.
func (s *Service) AddItem(it Item) (Item, error) {
	if err := validateItem(it); err != nil {
		return Item{}, err
	}
	w, err := s.store.GetWarehouse(it.Warehouse)
	if err != nil {
		return Item{}, err
	}
	items, err := s.store.ListItems(it.Warehouse)
	if err != nil {
		return Item{}, err
	}
	used := 0
	for _, other := range items {
		if other.ID != it.ID {
			used += other.Qty
		}
	}
	if used+it.Qty > w.Capacity {
		return Item{}, ErrWarehouseFull
	}
	it.UpdatedAt = s.now().UTC()
	if err := s.store.PutItem(it); err != nil {
		return Item{}, err
	}
	return it, nil
}

// AddWarehouse validates and stores a warehouse.
func (s *Service) AddWarehouse(w Warehouse) (Warehouse, error) {
	if err := validateWarehouse(w); err != nil {
		return Warehouse{}, err
	}
	if err := s.store.PutWarehouse(w); err != nil {
		return Warehouse{}, err
	}
	return w, nil
}

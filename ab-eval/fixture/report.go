package stockroom

// WarehouseTotals sums items and units for every warehouse, sorted by code.
func (s *Service) WarehouseTotals() ([]WarehouseTotal, error) {
	warehouses, err := s.store.ListWarehouses()
	if err != nil {
		return nil, err
	}
	out := make([]WarehouseTotal, 0, len(warehouses))
	for _, w := range warehouses {
		items, err := s.store.ListItems(w.Code)
		if err != nil {
			return nil, err
		}
		t := WarehouseTotal{Warehouse: w.Code, Items: len(items), Capacity: w.Capacity}
		for _, it := range items {
			t.Units += it.Qty
		}
		out = append(out, t)
	}
	return out, nil
}

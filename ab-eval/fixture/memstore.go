package stockroom

import (
	"sort"
	"sync"
)

// MemStore is an in-memory Store.
type MemStore struct {
	mu         sync.RWMutex
	warehouses map[string]Warehouse
	items      map[string]Item
}

// NewMemStore returns an empty MemStore.
func NewMemStore() *MemStore {
	return &MemStore{
		warehouses: map[string]Warehouse{},
		items:      map[string]Item{},
	}
}

func (m *MemStore) PutWarehouse(w Warehouse) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.warehouses[w.Code] = w
	return nil
}

func (m *MemStore) GetWarehouse(code string) (Warehouse, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	w, ok := m.warehouses[code]
	if !ok {
		return Warehouse{}, ErrWarehouseNotFound
	}
	return w, nil
}

func (m *MemStore) ListWarehouses() ([]Warehouse, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Warehouse, 0, len(m.warehouses))
	for _, w := range m.warehouses {
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out, nil
}

func (m *MemStore) DeleteWarehouse(code string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.warehouses[code]; !ok {
		return ErrWarehouseNotFound
	}
	for _, it := range m.items {
		if it.Warehouse == code {
			return ErrWarehouseInUse
		}
	}
	delete(m.warehouses, code)
	return nil
}

func (m *MemStore) PutItem(it Item) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.warehouses[it.Warehouse]; !ok {
		return ErrWarehouseNotFound
	}
	m.items[it.ID] = it
	return nil
}

func (m *MemStore) GetItem(id string) (Item, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	it, ok := m.items[id]
	if !ok {
		return Item{}, ErrItemNotFound
	}
	return it, nil
}

// ListItems returns items sorted by ID. An empty warehouse code means all.
func (m *MemStore) ListItems(warehouse string) ([]Item, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Item, 0, len(m.items))
	for _, it := range m.items {
		if warehouse == "" || it.Warehouse == warehouse {
			out = append(out, it)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (m *MemStore) DeleteItem(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.items[id]; !ok {
		return ErrItemNotFound
	}
	delete(m.items, id)
	return nil
}

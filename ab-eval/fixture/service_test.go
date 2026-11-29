package stockroom

import (
	"errors"
	"testing"
	"time"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	fixed := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	svc := NewService(NewMemStore(), func() time.Time { return fixed })
	if _, err := svc.AddWarehouse(Warehouse{Code: "MAIN", Name: "Main", Capacity: 10}); err != nil {
		t.Fatal(err)
	}
	return svc
}

func TestAddItemStampsTime(t *testing.T) {
	svc := newTestService(t)
	it, err := svc.AddItem(Item{ID: "i1", Name: "bolt", Warehouse: "MAIN", Qty: 4})
	if err != nil {
		t.Fatal(err)
	}
	if !it.UpdatedAt.Equal(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Fatalf("UpdatedAt = %v", it.UpdatedAt)
	}
}

func TestAddItemCapacity(t *testing.T) {
	svc := newTestService(t)
	if _, err := svc.AddItem(Item{ID: "i1", Name: "bolt", Warehouse: "MAIN", Qty: 8}); err != nil {
		t.Fatal(err)
	}
	_, err := svc.AddItem(Item{ID: "i2", Name: "nut", Warehouse: "MAIN", Qty: 3})
	if !errors.Is(err, ErrWarehouseFull) {
		t.Fatalf("got %v", err)
	}
	// Replacing an item does not count its old quantity twice.
	if _, err := svc.AddItem(Item{ID: "i1", Name: "bolt", Warehouse: "MAIN", Qty: 10}); err != nil {
		t.Fatalf("replace: %v", err)
	}
}

func TestAddItemUnknownWarehouse(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.AddItem(Item{ID: "i1", Name: "bolt", Warehouse: "NOPE", Qty: 1})
	if !errors.Is(err, ErrWarehouseNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestValidation(t *testing.T) {
	svc := newTestService(t)
	cases := []struct {
		name string
		run  func() error
	}{
		{"bad code", func() error { _, e := svc.AddWarehouse(Warehouse{Code: "x", Name: "n", Capacity: 1}); return e }},
		{"no name", func() error { _, e := svc.AddWarehouse(Warehouse{Code: "OK", Capacity: 1}); return e }},
		{"zero capacity", func() error { _, e := svc.AddWarehouse(Warehouse{Code: "OK", Name: "n"}); return e }},
		{"no id", func() error { _, e := svc.AddItem(Item{Name: "n", Warehouse: "MAIN"}); return e }},
		{"negative qty", func() error { _, e := svc.AddItem(Item{ID: "i", Name: "n", Warehouse: "MAIN", Qty: -1}); return e }},
		{"no warehouse", func() error { _, e := svc.AddItem(Item{ID: "i", Name: "n"}); return e }},
	}
	for _, c := range cases {
		if err := c.run(); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: got %v", c.name, err)
		}
	}
}

func TestWarehouseTotals(t *testing.T) {
	svc := newTestService(t)
	if _, err := svc.AddWarehouse(Warehouse{Code: "AUX", Name: "Aux", Capacity: 5}); err != nil {
		t.Fatal(err)
	}
	for _, it := range []Item{
		{ID: "i1", Name: "a", Warehouse: "MAIN", Qty: 2},
		{ID: "i2", Name: "b", Warehouse: "MAIN", Qty: 5},
	} {
		if _, err := svc.AddItem(it); err != nil {
			t.Fatal(err)
		}
	}
	got, err := svc.WarehouseTotals()
	if err != nil {
		t.Fatal(err)
	}
	want := []WarehouseTotal{
		{Warehouse: "AUX", Items: 0, Units: 0, Capacity: 5},
		{Warehouse: "MAIN", Items: 2, Units: 7, Capacity: 10},
	}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %+v", got)
	}
}

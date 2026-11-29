package stockroom

import (
	"errors"
	"testing"
)

func seeded(t *testing.T) *MemStore {
	t.Helper()
	s := NewMemStore()
	for _, w := range []Warehouse{{"B2", "Back", 50}, {"A1", "Front", 100}} {
		if err := s.PutWarehouse(w); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func TestMemStoreWarehousesSorted(t *testing.T) {
	list, err := seeded(t).ListWarehouses()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Code != "A1" || list[1].Code != "B2" {
		t.Fatalf("got %+v", list)
	}
}

func TestMemStoreGetMissingWarehouse(t *testing.T) {
	_, err := seeded(t).GetWarehouse("ZZ")
	if !errors.Is(err, ErrWarehouseNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestMemStoreItemNeedsWarehouse(t *testing.T) {
	err := seeded(t).PutItem(Item{ID: "i1", Name: "n", Warehouse: "ZZ"})
	if !errors.Is(err, ErrWarehouseNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestMemStoreListItemsFilter(t *testing.T) {
	s := seeded(t)
	for _, it := range []Item{
		{ID: "i2", Name: "b", Warehouse: "B2", Qty: 1},
		{ID: "i1", Name: "a", Warehouse: "A1", Qty: 2},
		{ID: "i3", Name: "c", Warehouse: "A1", Qty: 3},
	} {
		if err := s.PutItem(it); err != nil {
			t.Fatal(err)
		}
	}
	all, _ := s.ListItems("")
	if len(all) != 3 || all[0].ID != "i1" {
		t.Fatalf("all: %+v", all)
	}
	a1, _ := s.ListItems("A1")
	if len(a1) != 2 {
		t.Fatalf("A1: %+v", a1)
	}
}

func TestMemStoreDeleteWarehouseInUse(t *testing.T) {
	s := seeded(t)
	if err := s.PutItem(Item{ID: "i1", Name: "a", Warehouse: "A1", Qty: 1}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteWarehouse("A1"); !errors.Is(err, ErrWarehouseInUse) {
		t.Fatalf("got %v", err)
	}
	if err := s.DeleteItem("i1"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteWarehouse("A1"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteWarehouse("A1"); !errors.Is(err, ErrWarehouseNotFound) {
		t.Fatalf("got %v", err)
	}
}

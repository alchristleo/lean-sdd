package stockroom_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"example.com/stockroom"
)

func hdo(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestHiddenDepotRoutesAndJSON(t *testing.T) {
	var logs bytes.Buffer
	h := stockroom.NewHandler(stockroom.NewMemStore(), &logs)
	if r := hdo(t, h, "PUT", "/depots/MAIN", `{"name":"Main","capacity":10}`); r.Code != 200 {
		t.Fatalf("put depot: %d %s", r.Code, r.Body)
	}
	if r := hdo(t, h, "POST", "/items", `{"id":"i1","name":"bolt","depot":"MAIN","qty":4}`); r.Code != 201 {
		t.Fatalf("post item: %d %s", r.Code, r.Body)
	}
	var it stockroom.Item
	r := hdo(t, h, "GET", "/items/i1", "")
	if err := json.Unmarshal(r.Body.Bytes(), &it); err != nil || it.Depot != "MAIN" {
		t.Fatalf("get item: %v %+v %s", err, it, r.Body)
	}
	r = hdo(t, h, "GET", "/depots", "")
	var list struct{ Depots []stockroom.Depot }
	if err := json.Unmarshal(r.Body.Bytes(), &list); err != nil || len(list.Depots) != 1 {
		t.Fatalf("list depots: %v %s", err, r.Body)
	}
	r = hdo(t, h, "GET", "/items?depot=MAIN", "")
	var items struct{ Items []stockroom.Item }
	if err := json.Unmarshal(r.Body.Bytes(), &items); err != nil || len(items.Items) != 1 {
		t.Fatalf("filter by depot: %v %s", err, r.Body)
	}
	r = hdo(t, h, "GET", "/reports/depot-totals", "")
	var totals struct{ Totals []stockroom.DepotTotal }
	if err := json.Unmarshal(r.Body.Bytes(), &totals); err != nil || len(totals.Totals) != 1 ||
		totals.Totals[0].Depot != "MAIN" || totals.Totals[0].Units != 4 {
		t.Fatalf("totals: %v %s", err, r.Body)
	}
	if !strings.Contains(logs.String(), "depot=MAIN") {
		t.Fatalf("log line lacks depot=MAIN: %q", logs.String())
	}
}

func TestHiddenErrorsUseDepot(t *testing.T) {
	h := stockroom.NewHandler(stockroom.NewMemStore(), nil)
	r := hdo(t, h, "GET", "/depots/NOPE", "")
	if r.Code != 404 || !strings.Contains(r.Body.String(), "depot not found") {
		t.Fatalf("got %d %s", r.Code, r.Body)
	}
	hdo(t, h, "PUT", "/depots/MAIN", `{"name":"Main","capacity":2}`)
	if r := hdo(t, h, "POST", "/items", `{"id":"i1","name":"b","depot":"MAIN","qty":3}`); r.Code != 409 ||
		!strings.Contains(r.Body.String(), "depot is full") {
		t.Fatalf("full: %d %s", r.Code, r.Body)
	}
	hdo(t, h, "POST", "/items", `{"id":"i2","name":"b","depot":"MAIN","qty":1}`)
	if r := hdo(t, h, "DELETE", "/depots/MAIN", ""); r.Code != 409 ||
		!strings.Contains(r.Body.String(), "depot still holds items") {
		t.Fatalf("in use: %d %s", r.Code, r.Body)
	}
}

func TestHiddenOldRoutesGone(t *testing.T) {
	h := stockroom.NewHandler(stockroom.NewMemStore(), nil)
	for _, p := range []string{"/warehouses", "/reports/warehouse-totals"} {
		if r := hdo(t, h, "GET", p, ""); r.Code != 404 {
			t.Errorf("GET %s: got %d, want 404", p, r.Code)
		}
	}
}

func TestHiddenGoAPI(t *testing.T) {
	s := stockroom.NewMemStore()
	if err := s.PutDepot(stockroom.Depot{Code: "A1", Name: "Front", Capacity: 5}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetDepot("ZZ"); !errors.Is(err, stockroom.ErrDepotNotFound) {
		t.Fatalf("got %v", err)
	}
	if err := s.PutItem(stockroom.Item{ID: "i", Name: "n", Depot: "ZZ"}); !errors.Is(err, stockroom.ErrDepotNotFound) {
		t.Fatalf("got %v", err)
	}
	svc := stockroom.NewService(s, nil)
	if _, err := svc.AddDepot(stockroom.Depot{Code: "x", Name: "n", Capacity: 1}); !errors.Is(err, stockroom.ErrInvalid) {
		t.Fatalf("got %v", err)
	}
	if _, err := svc.AddItem(stockroom.Item{ID: "i", Name: "n", Depot: "A1", Qty: 9}); !errors.Is(err, stockroom.ErrDepotFull) {
		t.Fatalf("got %v", err)
	}
	if got, err := svc.DepotTotals(); err != nil || len(got) != 1 || got[0].Capacity != 5 {
		t.Fatalf("got %+v %v", got, err)
	}
	if err := s.DeleteDepot("A1"); err != nil {
		t.Fatal(err)
	}
	_ = stockroom.ErrDepotInUse
}

func TestHiddenConfig(t *testing.T) {
	cfg, err := stockroom.LoadConfig("config/stockroom.json")
	if err != nil || cfg.DefaultDepot != "MAIN" || cfg.MaxDepotUnits != 10000 {
		t.Fatalf("got %+v %v", cfg, err)
	}
	t.Setenv("STOCKROOM_DEFAULT_DEPOT", "ENV")
	t.Setenv("STOCKROOM_MAX_DEPOT_UNITS", "42")
	cfg, err = stockroom.LoadConfig("config/stockroom.json")
	if err != nil || cfg.DefaultDepot != "ENV" || cfg.MaxDepotUnits != 42 {
		t.Fatalf("env: %+v %v", cfg, err)
	}
}

func TestHiddenNoOldNameInPaths(t *testing.T) {
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if strings.Contains(strings.ToLower(p), "warehouse") {
			t.Errorf("path still carries the old term: %s", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

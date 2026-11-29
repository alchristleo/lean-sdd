package stockroom

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func newTestHandler(t *testing.T) (http.Handler, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	h := NewHandler(NewMemStore(), &logs)
	if r := do(t, h, "PUT", "/warehouses/MAIN", `{"name":"Main","capacity":10}`); r.Code != 200 {
		t.Fatalf("seed warehouse: %d %s", r.Code, r.Body)
	}
	return h, &logs
}

func TestWarehouseCRUD(t *testing.T) {
	h, _ := newTestHandler(t)
	r := do(t, h, "GET", "/warehouses/MAIN", "")
	if r.Code != 200 || !strings.Contains(r.Body.String(), `"capacity":10`) {
		t.Fatalf("get: %d %s", r.Code, r.Body)
	}
	r = do(t, h, "GET", "/warehouses", "")
	var list struct{ Warehouses []Warehouse }
	if err := json.Unmarshal(r.Body.Bytes(), &list); err != nil || len(list.Warehouses) != 1 {
		t.Fatalf("list: %v %s", err, r.Body)
	}
	if r = do(t, h, "DELETE", "/warehouses/MAIN", ""); r.Code != 204 {
		t.Fatalf("delete: %d", r.Code)
	}
	r = do(t, h, "GET", "/warehouses/MAIN", "")
	if r.Code != 404 || !strings.Contains(r.Body.String(), "warehouse not found") {
		t.Fatalf("after delete: %d %s", r.Code, r.Body)
	}
}

func TestPutWarehouseRejectsBadInput(t *testing.T) {
	h, _ := newTestHandler(t)
	for _, c := range []struct{ path, body string }{
		{"/warehouses/bad", `{"name":"n","capacity":1}`},
		{"/warehouses/OK", `{"name":"n","capacity":0}`},
		{"/warehouses/OK", `{"name":"n","capacity":1,"extra":true}`},
		{"/warehouses/OK", `not json`},
	} {
		if r := do(t, h, "PUT", c.path, c.body); r.Code != 400 {
			t.Errorf("%s %s: got %d", c.path, c.body, r.Code)
		}
	}
}

func TestItemLifecycle(t *testing.T) {
	h, _ := newTestHandler(t)
	r := do(t, h, "POST", "/items", `{"id":"i1","name":"bolt","warehouse":"MAIN","qty":3,"tags":["m6"]}`)
	if r.Code != 201 {
		t.Fatalf("post: %d %s", r.Code, r.Body)
	}
	r = do(t, h, "GET", "/items/i1", "")
	var it Item
	if err := json.Unmarshal(r.Body.Bytes(), &it); err != nil || it.Warehouse != "MAIN" || it.Qty != 3 {
		t.Fatalf("get: %v %+v", err, it)
	}
	if r = do(t, h, "DELETE", "/items/i1", ""); r.Code != 204 {
		t.Fatalf("delete: %d", r.Code)
	}
	if r = do(t, h, "GET", "/items/i1", ""); r.Code != 404 {
		t.Fatalf("get after delete: %d", r.Code)
	}
}

func TestPostItemErrors(t *testing.T) {
	h, _ := newTestHandler(t)
	if r := do(t, h, "POST", "/items", `{"id":"i1","name":"b","warehouse":"NOPE","qty":1}`); r.Code != 404 {
		t.Errorf("unknown warehouse: %d", r.Code)
	}
	if r := do(t, h, "POST", "/items", `{"id":"i1","name":"b","warehouse":"MAIN","qty":11}`); r.Code != 409 {
		t.Errorf("full: %d", r.Code)
	}
	if r := do(t, h, "POST", "/items", `{"id":"","name":"b","warehouse":"MAIN","qty":1}`); r.Code != 400 {
		t.Errorf("invalid: %d", r.Code)
	}
}

func TestListItemsByWarehouse(t *testing.T) {
	h, _ := newTestHandler(t)
	do(t, h, "PUT", "/warehouses/AUX", `{"name":"Aux","capacity":10}`)
	do(t, h, "POST", "/items", `{"id":"i1","name":"a","warehouse":"MAIN","qty":1}`)
	do(t, h, "POST", "/items", `{"id":"i2","name":"b","warehouse":"AUX","qty":1}`)
	r := do(t, h, "GET", "/items?warehouse=AUX", "")
	var out struct{ Items []Item }
	if err := json.Unmarshal(r.Body.Bytes(), &out); err != nil || len(out.Items) != 1 || out.Items[0].ID != "i2" {
		t.Fatalf("got %v %s", err, r.Body)
	}
}

func TestDeleteWarehouseWithItemsConflicts(t *testing.T) {
	h, _ := newTestHandler(t)
	do(t, h, "POST", "/items", `{"id":"i1","name":"a","warehouse":"MAIN","qty":1}`)
	if r := do(t, h, "DELETE", "/warehouses/MAIN", ""); r.Code != 409 {
		t.Fatalf("got %d", r.Code)
	}
}

func TestTotalsReport(t *testing.T) {
	h, _ := newTestHandler(t)
	do(t, h, "POST", "/items", `{"id":"i1","name":"a","warehouse":"MAIN","qty":4}`)
	r := do(t, h, "GET", "/reports/warehouse-totals", "")
	if r.Code != 200 || !strings.Contains(r.Body.String(), `"units":4`) {
		t.Fatalf("got %d %s", r.Code, r.Body)
	}
}

func TestRequestLog(t *testing.T) {
	h, logs := newTestHandler(t)
	do(t, h, "GET", "/items?warehouse=MAIN", "")
	if !strings.Contains(logs.String(), "GET /items 200") || !strings.Contains(logs.String(), "warehouse=MAIN") {
		t.Fatalf("log: %q", logs.String())
	}
}

func TestNilLogWriter(t *testing.T) {
	h := NewHandler(NewMemStore(), nil)
	if r := do(t, h, "GET", "/warehouses", ""); r.Code != 200 {
		t.Fatalf("got %d", r.Code)
	}
}

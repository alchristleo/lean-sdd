package stockroom

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// NewHandler wires the HTTP API over store and logs requests to logw.
func NewHandler(store Store, logw io.Writer) http.Handler {
	svc := NewService(store, nil)
	h := &handlers{svc: svc, store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /warehouses", h.listWarehouses)
	mux.HandleFunc("PUT /warehouses/{code}", h.putWarehouse)
	mux.HandleFunc("GET /warehouses/{code}", h.getWarehouse)
	mux.HandleFunc("DELETE /warehouses/{code}", h.deleteWarehouse)
	mux.HandleFunc("POST /items", h.postItem)
	mux.HandleFunc("GET /items", h.listItems)
	mux.HandleFunc("GET /items/{id}", h.getItem)
	mux.HandleFunc("DELETE /items/{id}", h.deleteItem)
	mux.HandleFunc("GET /reports/warehouse-totals", h.warehouseTotals)
	if logw == nil {
		return mux
	}
	return logRequests(logw, mux)
}

type handlers struct {
	svc   *Service
	store Store
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, ErrWarehouseNotFound), errors.Is(err, ErrItemNotFound):
		status = http.StatusNotFound
	case errors.Is(err, ErrWarehouseFull), errors.Is(err, ErrWarehouseInUse):
		status = http.StatusConflict
	case errors.Is(err, ErrInvalid):
		status = http.StatusBadRequest
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return errors.Join(ErrInvalid, err)
	}
	return nil
}

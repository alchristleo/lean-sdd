package stockroom

import "net/http"

func (h *handlers) listWarehouses(w http.ResponseWriter, r *http.Request) {
	list, err := h.store.ListWarehouses()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"warehouses": list})
}

func (h *handlers) putWarehouse(w http.ResponseWriter, r *http.Request) {
	var in Warehouse
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	in.Code = r.PathValue("code")
	out, err := h.svc.AddWarehouse(in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *handlers) getWarehouse(w http.ResponseWriter, r *http.Request) {
	out, err := h.store.GetWarehouse(r.PathValue("code"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *handlers) deleteWarehouse(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteWarehouse(r.PathValue("code")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) warehouseTotals(w http.ResponseWriter, r *http.Request) {
	totals, err := h.svc.WarehouseTotals()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"totals": totals})
}

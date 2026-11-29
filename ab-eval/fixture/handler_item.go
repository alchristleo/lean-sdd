package stockroom

import "net/http"

func (h *handlers) postItem(w http.ResponseWriter, r *http.Request) {
	var in Item
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	out, err := h.svc.AddItem(in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (h *handlers) listItems(w http.ResponseWriter, r *http.Request) {
	list, err := h.store.ListItems(r.URL.Query().Get("warehouse"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": list})
}

func (h *handlers) getItem(w http.ResponseWriter, r *http.Request) {
	out, err := h.store.GetItem(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *handlers) deleteItem(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteItem(r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

package inventory

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

type Handler struct{ svc *Service }

func NewHandler(s *Service) *Handler { return &Handler{svc: s} }

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /products/{id}/stock", h.stock)
}

func (h *Handler) stock(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	total, err := h.svc.Total(r.Context(), id)
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		writeJSON(w, http.StatusGatewayTimeout, map[string]string{"error": "inventory timeout"})
	case err != nil:
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
	default:
		writeJSON(w, http.StatusOK, map[string]any{"product_id": id, "total": total})
	}
}

// Duplicated from product; extracted into a shared package in Module 5.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

package product

import (
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"sync/atomic"
)

type Handler struct{ store Store }

func NewHandler(s Store) *Handler { return &Handler{store: s} }

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /products", h.list)
	mux.HandleFunc("GET /products/{id}", h.get)
	mux.HandleFunc("POST /products", h.create)
	mux.HandleFunc("DELETE /products/{id}", h.delete)
	mux.HandleFunc("POST /products/bulk", h.bulk)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	ps, err := h.store.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, ps)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	p, err := h.store.Get(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal error")
	default:
		writeJSON(w, http.StatusOK, p)
	}
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var p Product
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil || p.ID == "" || p.Price < 0 {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if err := h.store.Create(r.Context(), p); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

type apiError struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, apiError{Error: msg})
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	err := h.store.Delete(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal error")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

const bulkWorkers = 3

type bulkResult struct {
	Created int64 `json:"created"`
	Failed  int64 `json:"failed"`
}

// bulk creates products with a fixed pool of worker goroutines fed by a channel.
func (h *Handler) bulk(w http.ResponseWriter, r *http.Request) {
	var items []Product
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&items); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}

	ctx := r.Context()
	jobs := make(chan Product) // unbuffered: producer blocks until a worker is free
	var created, failed atomic.Int64
	var wg sync.WaitGroup

	// Workers: each drains jobs until the channel is closed.
	for range bulkWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range jobs {
				if p.ID == "" || p.Price < 0 {
					failed.Add(1)
					continue
				}
				if err := h.store.Create(ctx, p); err != nil {
					failed.Add(1)
					continue
				}
				created.Add(1)
			}
		}()
	}

	// Producer: stop early if the client disconnects.
produce:
	for _, p := range items {
		select {
		case jobs <- p:
		case <-ctx.Done():
			break produce
		}
	}
	close(jobs) // signals workers to exit their range loop
	wg.Wait()

	writeJSON(w, http.StatusOK, bulkResult{Created: created.Load(), Failed: failed.Load()})
}

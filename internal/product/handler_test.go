package product

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestMux(t *testing.T) *http.ServeMux {
	t.Helper()
	store := NewMemStore()
	if err := store.Create(t.Context(), Product{ID: "p1", Name: "Shoe", Price: 199900}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	mux := http.NewServeMux()
	NewHandler(store).Register(mux)
	return mux
}

func TestHandler(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{"list", http.MethodGet, "/products", "", http.StatusOK, `"id":"p1"`},
		{"get existing", http.MethodGet, "/products/p1", "", http.StatusOK, `"name":"Shoe"`},
		{"get missing", http.MethodGet, "/products/nope", "", http.StatusNotFound, `"error":"product not found"`},
		{"create valid", http.MethodPost, "/products", `{"id":"p2","name":"Bag","price":4999}`, http.StatusCreated, `"id":"p2"`},
		{"create unknown field", http.MethodPost, "/products", `{"id":"p3","bogus":1}`, http.StatusBadRequest, `"error":"invalid body"`},
		{"create negative price", http.MethodPost, "/products", `{"id":"p4","price":-1}`, http.StatusBadRequest, `"error"`},
		{"create missing id", http.MethodPost, "/products", `{"name":"x"}`, http.StatusBadRequest, `"error"`},
		{"delete existing", http.MethodDelete, "/products/p1", "", http.StatusNoContent, ""},
		{"delete missing", http.MethodDelete, "/products/nope", "", http.StatusNotFound, `"error":"product not found"`},
		{"bulk all valid", http.MethodPost, "/products/bulk", `[{"id":"b1","price":1},{"id":"b2","price":2},{"id":"b3","price":3}]`, http.StatusOK, `{"created":3,"failed":0}`},
		{"bulk mixed", http.MethodPost, "/products/bulk", `[{"id":"b1","price":1},{"id":"","price":2},{"id":"b3","price":-1}]`, http.StatusOK, `{"created":1,"failed":2}`},
		{"bulk not an array", http.MethodPost, "/products/bulk", `{"id":"x"}`, http.StatusBadRequest, `"error"`},
		{"wrong method", http.MethodPut, "/products/p1", "", http.StatusMethodNotAllowed, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mux := newTestMux(t)

			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tc.wantStatus, rec.Body)
			}
			if tc.wantBody != "" && !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Errorf("body = %s, want substring %s", rec.Body, tc.wantBody)
			}
		})
	}
}

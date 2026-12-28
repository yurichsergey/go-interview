package exercise

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthGet(t *testing.T) {
	rec := httptest.NewRecorder()
	Health(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("GET status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "ok" {
		t.Errorf("GET body = %q, want \"ok\"", rec.Body.String())
	}
}

func TestHealthOtherMethods(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodDelete, http.MethodPut} {
		t.Run(method, func(t *testing.T) {
			rec := httptest.NewRecorder()
			Health(rec, httptest.NewRequest(method, "/health", nil))
			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("%s status = %d, want 405", method, rec.Code)
			}
			if got := rec.Header().Get("Allow"); got != "GET" {
				t.Errorf("%s Allow header = %q, want \"GET\"", method, got)
			}
		})
	}
}

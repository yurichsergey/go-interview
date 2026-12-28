package exercise

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestGreet(t *testing.T) {
	q := url.Values{"name": {"Ann Lee"}}
	req := httptest.NewRequest(http.MethodGet, "/greet?"+q.Encode(), nil)
	rec := httptest.NewRecorder()
	Greet(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "Hello, Ann Lee!" {
		t.Errorf("body = %q, want \"Hello, Ann Lee!\"", rec.Body.String())
	}
}

func TestGreetMissingName(t *testing.T) {
	for _, target := range []string{"/greet", "/greet?name="} {
		rec := httptest.NewRecorder()
		Greet(rec, httptest.NewRequest(http.MethodGet, target, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("GET %s status = %d, want 400", target, rec.Code)
		}
	}
}

package exercise

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchBodyOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello"))
	}))
	defer srv.Close()

	got, err := FetchBody(context.Background(), srv.URL)
	if err != nil || got != "hello" {
		t.Errorf("FetchBody() = %q, %v; want \"hello\", nil", got, err)
	}
}

func TestFetchBodyBadStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	if _, err := FetchBody(context.Background(), srv.URL); err == nil {
		t.Error("FetchBody with a 500 response returned nil error")
	}
}

func TestFetchBodyCancelled(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("never read"))
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := FetchBody(ctx, srv.URL); err == nil {
		t.Error("FetchBody with a cancelled context returned nil error")
	}
}

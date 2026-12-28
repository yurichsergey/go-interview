package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	h := func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hello %s", r.Header.Get("X-Name"))
	}

	req := httptest.NewRequest(http.MethodGet, "/greet", nil)
	req.Header.Set("X-Name", "ann")

	rec := httptest.NewRecorder()
	h(rec, req)
	fmt.Println(rec.Body.String())
}

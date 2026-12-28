package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	h := func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}

	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodGet, "/missing", nil))
	fmt.Println(rec.Code)
	fmt.Printf("%q\n", rec.Body.String())
}

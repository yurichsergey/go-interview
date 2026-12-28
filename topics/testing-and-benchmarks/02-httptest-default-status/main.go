package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	h := func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "hello")
	}

	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	fmt.Println(rec.Code, rec.Header().Get("Content-Type"))
}

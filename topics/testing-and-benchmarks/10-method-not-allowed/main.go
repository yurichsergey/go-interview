package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	h := func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			fmt.Fprint(w, "got it")
		default:
			http.Error(w, "nope", http.StatusMethodNotAllowed)
		}
	}

	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodPost, "/", nil))
	fmt.Println(rec.Code)
	fmt.Printf("%q\n", rec.Body.String())
}

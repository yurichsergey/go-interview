//go:build solution

package exercise

import (
	"fmt"
	"net/http"
)

// Greet reads the "name" query parameter. If it is set, Greet answers 200 with the
// text "Hello, <name>!". If it is missing or empty, Greet answers 400 Bad Request
// with the text "name required".
func Greet(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "Hello, %s!", name)
}

//go:build solution

package exercise

import "net/http"

// Health answers GET requests with 200 and the body "ok". Any other method gets
// 405 Method Not Allowed, with an Allow header that lists GET.
func Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

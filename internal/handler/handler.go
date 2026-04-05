package handler

import "net/http"

// HelloHandler returns a simple HTTP handler that responds with "Hello, World!".
func HelloHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello, World!")) //nolint:errcheck
	})
}

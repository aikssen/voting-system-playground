package httpapi

import (
	"bytes"
	"io"
	"net/http"
)

func BodyLimit(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
				buf, err := io.ReadAll(r.Body)
				if err != nil {
					WriteMessage(w, http.StatusRequestEntityTooLarge, CodeValidationFailed, "Request body too large")
					return
				}
				r.Body = io.NopCloser(bytes.NewReader(buf))
			}
			next.ServeHTTP(w, r)
		})
	}
}

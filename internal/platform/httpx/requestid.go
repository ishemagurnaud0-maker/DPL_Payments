package httpx

import (
	"context"
	"crypto/rand"
	"net/http"
	"log/slog"

	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/logging"
)

const RequestIDHeader = "X-Request-ID"

type RequestIDKey struct{}

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)

		if !validRequestID(id) {
			id = rand.Text()
		}
		ctx := context.WithValue(r.Context(), RequestIDKey{}, id)
		ctx = logging.With(ctx,slog.String("request_id", id))
		w.Header().Set(RequestIDHeader, id)

		next.ServeHTTP(w, r.WithContext(ctx))

	})
}


func validRequestID(id string) bool {
	return id != ""
}
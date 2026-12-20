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

func RequestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(RequestIDKey{}).(string)
	return id
}


func validRequestID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}

	for _, c := range id {
		switch {
			case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_':
			default:
				return false
		}
	}
	return true
}
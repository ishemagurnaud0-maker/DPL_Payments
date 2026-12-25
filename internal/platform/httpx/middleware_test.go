package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/httpx"
)

func TestRequestID(t *testing.T){
	tests  := []struct{
		name, header string
		keep bool
	}{
	{"generated when missing", "", false},
	{"kept when valid", "checkout-7f3a", true},
	{"replaced when invalid", "bad in\nlevel=ERROR", false},
	}

	for _, td := range tests {
		t.Run(td.name, func(t *testing.T) {
			var seen string
			h := httpx.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				seen = httpx.RequestIDFrom(r.Context())
				t.Logf("request_id = %q", seen)
			}))

			req := httptest.NewRequest("GET", "/", nil)
			req.Header.Set(httpx.RequestIDHeader, td.header)
			rr := httptest.NewRecorder()

			h.ServeHTTP(rr, req)

			got := rr.Header().Get(httpx.RequestIDHeader)
			if got != seen || got == ""  {
				t.Fatalf("response ID %q, handler saw %q: want the same, non-empty ID", got, seen)
			}

			if (got == td.header) != td.keep {
				t.Errorf("ID = %q for header %q, keep = %v", got, td.header, td.keep)
			}
		})
	}
}


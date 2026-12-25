package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/httpx"
)


func TestDecodeJSON(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		status  int
		want    string
	}{
		{"valid", `{"amount": 500}`, 200, ""},
		{"empty", ``, 400, "body must not empty"},
		{"malformed", `{"amount": 5`, 400, "malformed JSON"},
		{"wrong type", `{"amount": "500"},`, 400, `field "amount" must be of type 64`},
		{"unknown field", `{"amount": 500, "amout": 699}`, 400, `unknown field "amout"`},
		{"two values",`{"amount: 1"}{"amount": 2}`, 400, "body must contain one JSON value"}, 
	}

	for _, td := range tests {
		t.Run(td.name, func(t *testing.T){
			h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){

				 var in struct { 
					Amount  int64 `json:"amount"`
				}

				 if err := httpx.DecodeJSON(w, r, &in); err != nil {
					httpx.ErrorResponse(w, r, err)
					return
				 } 
				 httpx.WriteJSON(w, r, http.StatusOK, in)
			})
			rr := httptest.NewRecorder()
			h.ServeHTTP(rr, httptest.NewRequest("POST", "/", strings.NewReader(td.body)))

			if rr.Code != td.status {
				t.Fatalf("status = %d, want %d", rr.Code, td.status)
			}

			if td.status != 200 {
				if got := decodeError(t, rr).Error.Message; got != td.want {
					t.Errorf("message = %q, want %q", got, td.want)
				} 
			}
			
		})
	}
}
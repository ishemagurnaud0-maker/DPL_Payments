package httpx_test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/apperrors"
	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/httpx"
	"fmt"
	"errors"
)


type errorResponse struct {
	Error struct {
		Code       string            `json:"code"`
		Message    string            `json:"message"`
		RequestID  string            `json:"request_id"`
		Fields     map[string]string `json:"fields"`
	} `json:"error"`
}


func decodeError(t *testing.T, rr *httptest.ResponseRecorder) errorResponse {
	t.Helper()
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var body errorResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body %q: %v", rr.Body, err)
	}

	return body

}



func TestError(t *testing.T) {
	invalid := &apperrors.ValidationError{}
	invalid.Add("amount", "must be positive")

	testsData := []struct{
		name     string
		err      error
		status   int
		code     string
		message  string
	}{
		{
			name: "not found",
			err: fmt.Errorf("account 42: %w", apperrors.ErrNotFound),
			status: 404,
			code: "not_found",
			message: "account 42 not found.",
		},

		{
			name: "conflict",
			err: fmt.Errorf("wallet 44 already exists: %w", apperrors.ErrConflict),
			status: 409,
			code: "conflict",
			message: "Wallet number already exists",
		},
		{
			name: "validation",
			err: invalid.Err(),
			status: 422,
			code: "invalid_input",
			message: "invalid input: amount",
		},
		{
			name: "internal",
			err: errors.New("dial tcp 10.0.0.7:5432: refused"),
			status: 500,
			code: "internal",
			message: "internal server error",
		},
	}

	for _, td := range testsData {
		t.Run(td.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			httpx.ErrorResponse(rr, httptest.NewRequest("GET", "/", nil), td.err)

			if rr.Code != td.status{
				t.Errorf("status = %d, want %d", rr.Code, td.status)
			}

			body := decodeError(t, rr)
			if body.Error.Code != td.code || body.Error.Message != td.message {
				t.Errorf("got code = %q and message = %q", body.Error.Code, body.Error.Message)
			}
		}) 
	}
}
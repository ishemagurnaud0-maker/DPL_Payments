package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"fmt"
	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/apperrors"
)

// errorBody which is the shape of every error response body

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	RequestID string            `json:"request_id,omitempty"`
	Fields    map[string]string `json:"fields,omitempty"`
}

type requestError struct {
	status int
	code string 
}

func classifyError(err error) (int, string) {
	var reqErr *requestError
	var valErr *apperrors.ValidationError

	switch {
		case errors.As(err, &reqErr):
			return reqErr.status, reqErr.code
		case errors.As(err, &valErr):
			return http.StatusBadRequest, "invalid_input"
		case errors.Is(err, apperrors.ErrNotFound):
			return http.StatusNotFound, "not_found"
		case errors.Is(err, apperrors.ErrConflict):
			return http.StatusConflict, "conflict"

		default:
			return http.StatusInternalServerError, "internal_error"	
	}
}


func ErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	status, code := classifyError(err)
	d := errorDetail{
		Code: code,
		Message: err.Error(),
	}

	if valErr, ok := errors.AsType[*apperrors.ValidationError](err); ok {
		d.Fields = valErr.Fields
	}
	if status >= 500 {
		slog.ErrorContext(r.Context(), "request failed", "err", err)
		d.Message = "internal server error"
	}

	writeError(w, r, status,d)

}


func writeError(w http.ResponseWriter, r *http.Request, status int, errDtl errorDetail) {
	errDtl.RequestID = RequestIDFrom(r.Context())
	body, _ := json.Marshal(errorBody{Error: errDtl})

	writeBody(w, status, body)
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	ErrorResponse(w, r, fmt.Errorf("route %w", apperrors.ErrNotFound))
}

func Conflict(w http.ResponseWriter, r *http.Request) {
	ErrorResponse(w, r, fmt.Errorf("request met with %w", apperrors.ErrConflict))
}

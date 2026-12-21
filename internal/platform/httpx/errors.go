package httpx

import (
	"net/http"
	"errors"
	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/apperrors"
)

// errorBody which is the shape of every error response body

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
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




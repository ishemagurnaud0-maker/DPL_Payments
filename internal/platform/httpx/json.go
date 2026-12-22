package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"log/slog"
	"runtime/debug"
)


const maxBodyBytes = 1 << 20

func WriteJSON(w http.ResponseWriter, r *http.Request,status int, v interface{}) {
	body,err := json.Marshal(v)
	if err != nil {
		ErrorResponse(w, r, fmt.Errorf("encode response err: %w", err))
		return 
	}
	writeBody(w, status, body)
}

func writeBody(w http.ResponseWriter, status int , body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(body, '\n'))
}

func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return decodeError(err)
	} 
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return badRequest("body must contain a single json value")
	}

	return nil
}

type RequestError struct {
	status int
	code   string
	msg    string
}

 func (r *RequestError) Error() string {
 	return r.msg
 }

func badRequest(msg string) error {
	return &RequestError{http.StatusBadRequest, "bad_request", msg}
}

func decodeError(err error) error {
	var syntaxError *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	var sizeErr *http.MaxBytesError

	switch {
		case errors.Is(err, io.EOF):
			return badRequest("body must not be empty")
		case errors.As(err, &syntaxError):
			return badRequest(fmt.Sprintf("malformed JSON at byte %d", syntaxError.Offset))
		case errors.Is(err, io.ErrUnexpectedEOF):
			return badRequest("malformed request")
		case errors.As(err, &typeErr):
			return badRequest(fmt.Sprintf("field %q must be of type %s", typeErr.Field, typeErr.Type))
		case strings.HasPrefix(err.Error(), "json: unknown field"):
			return badRequest(strings.TrimPrefix(err.Error(), "json: "))
		case errors.As(err, &sizeErr):
			msg := fmt.Sprintf("body must be at most %d bytes", sizeErr.Limit)
			return &RequestError{http.StatusRequestEntityTooLarge, "request body too big", msg}
		default:
			return badRequest("invalid JSON body")
	}
} 


func Recover(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				v := recover()
				if v == nil {
					return 
				}
				if v == http.ErrAbortHandler {
					panic(v)
				}
				logger.ErrorContext(r.Context(), "panic recovered", "panic", v, "stack", string(debug.Stack()))

				writeError(w, r, http.StatusInternalServerError, errorDetail{
					Code:    "internal",
					Message: "internal server error",
				})

			}()

			next.ServeHTTP(w, r)
		})

	}
}
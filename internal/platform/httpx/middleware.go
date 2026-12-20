package httpx

import (
	"net/http"
	"slices"
)


type Middleware func(http.Handler) http.Handler 


func Chain(h http.Handler, mw ...Middleware) http.Handler {
	for _, m := range slices.Backward(mw) {
		h = m(h)
	}
	return h
}



type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes int
}


func (r *statusRecorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}

	r.ResponseWriter.WriteHeader(status)
}	
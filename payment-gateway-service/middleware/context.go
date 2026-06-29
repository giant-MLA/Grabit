package middleware

import (
	"context"
	"net/http"
	"time"
)

// timeoutContext returns the parent context with a deadline `d` from now.
func timeoutContext(parent context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, d)
}

// statusRecorder lets middleware capture the response status code.
// Kept here to avoid an extra dependency on a 3rd party library.
type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

package httpx

import (
	"context"
	"net/http"
)

type requestIDKey struct{}

// WithRequestID returns a new context carrying request_id.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	if requestID == "" {
		return ctx
	}
	return context.WithValue(ctx, requestIDKey{}, requestID)
}

// RequestIDFromContext returns request_id if present.
func RequestIDFromContext(ctx context.Context) (string, bool) {
	v := ctx.Value(requestIDKey{})
	s, ok := v.(string)
	if !ok || s == "" {
		return "", false
	}
	return s, true
}

// RequestIDMiddleware is a small helper to attach request_id to the request context.
// Not wired into routes yet; intended for later auth/logging middleware chains.
func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prefer caller-provided request id; otherwise leave empty for now.
		// (We can generate one later when we add middleware + tracing.)
		rid := r.Header.Get("X-Request-ID")
		next.ServeHTTP(w, r.WithContext(WithRequestID(r.Context(), rid)))
	})
}



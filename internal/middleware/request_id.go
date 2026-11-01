package middleware

import (
	"context"
	"net/http"
	"strings"

	"student-api/pkg/idgen"
)

type ctxKeyRequestID struct{}

const HeaderXRequestID = "X-Request-ID"

// RequestID middleware injects or extracts an X-Request-ID header into the context and response.
func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqID := strings.TrimSpace(r.Header.Get(HeaderXRequestID))
			if reqID == "" {
				reqID = idgen.NewUUID()
			}

			// Add to response header
			w.Header().Set(HeaderXRequestID, reqID)

			// Store in request context
			ctx := context.WithValue(r.Context(), ctxKeyRequestID{}, reqID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetRequestID retrieves the request ID from the context, or returns "" if absent.
func GetRequestID(ctx context.Context) string {
	if val, ok := ctx.Value(ctxKeyRequestID{}).(string); ok {
		return val
	}
	return ""
}

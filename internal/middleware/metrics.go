package middleware

import (
	"net/http"
	"strconv"
	"time"

	"fsauth/internal/metrics"
)

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{w, http.StatusOK}
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metrics.IncActiveRequests()
		defer metrics.DecActiveRequests()

		start := time.Now()
		rw := newResponseWriter(w)

		next.ServeHTTP(rw, r)

		duration := time.Since(start)
		tenant := r.Header.Get("X-Tenant")
		if tenant == "" {
			tenant = "default"
		}

		metrics.RecordRequest(
			r.URL.Path,
			r.Method,
			strconv.Itoa(rw.statusCode),
			tenant,
			duration,
		)
	})
}

package middleware

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
)

type DebugLogger struct {
	enabled bool
	logger  *slog.Logger
}

func NewDebugLogger(enabled bool) *DebugLogger {
	return &DebugLogger{
		enabled: enabled,
		logger:  slog.Default(),
	}
}

func (d *DebugLogger) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if d.enabled {
			var logParts []string

			logParts = append(logParts, "=== INCOMING REQUEST ===")
			logParts = append(logParts, fmt.Sprintf("Method: %s", r.Method))
			logParts = append(logParts, fmt.Sprintf("URL: %s", r.URL.String()))
			logParts = append(logParts, fmt.Sprintf("Path: %s", r.URL.Path))
			logParts = append(logParts, fmt.Sprintf("RemoteAddr: %s", r.RemoteAddr))
			logParts = append(logParts, fmt.Sprintf("Host: %s", r.Host))

			logParts = append(logParts, "--- HEADERS ---")
			for name, values := range r.Header {
				for _, value := range values {
					logParts = append(logParts, fmt.Sprintf("%s: %s", name, value))
				}
			}

			if len(r.URL.Query()) > 0 {
				logParts = append(logParts, "--- QUERY PARAMETERS ---")
				for name, values := range r.URL.Query() {
					for _, value := range values {
						logParts = append(logParts, fmt.Sprintf("%s=%s", name, value))
					}
				}
			} else {
				logParts = append(logParts, "--- QUERY PARAMETERS ---")
				logParts = append(logParts, "(none)")
			}

			if r.Method == "POST" || r.Method == "PUT" {
				contentType := r.Header.Get("Content-Type")
				if strings.Contains(contentType, "application/x-www-form-urlencoded") ||
					strings.Contains(contentType, "multipart/form-data") {
					if err := r.ParseForm(); err == nil {
						if len(r.Form) > 0 {
							logParts = append(logParts, "--- FORM DATA ---")
							for name, values := range r.Form {
								for _, value := range values {
									logParts = append(logParts, fmt.Sprintf("%s=%s", name, value))
								}
							}
						}
					}
				}
			}

			if r.Body != nil {
				body, err := io.ReadAll(r.Body)
				if err == nil {
					if len(body) > 0 {
						logParts = append(logParts, "--- REQUEST BODY ---")
						logParts = append(logParts, string(body))
					} else {
						logParts = append(logParts, "--- REQUEST BODY ---")
						logParts = append(logParts, "(empty)")
					}
					r.Body = io.NopCloser(bytes.NewBuffer(body))
				}
			}

			logParts = append(logParts, "======================")

			d.logger.Debug(strings.Join(logParts, "\n"))
		}
		next.ServeHTTP(w, r)
	})
}

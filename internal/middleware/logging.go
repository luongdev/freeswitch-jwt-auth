package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

type contextKeyType string

const (
	TenantIDKey contextKeyType = "tenant_id"
	UserIDKey   contextKeyType = "user_id"
)

func SetTenantID(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, TenantIDKey, tenantID)
}

func GetTenantID(ctx context.Context) string {
	if id, ok := ctx.Value(TenantIDKey).(string); ok {
		return id
	}
	return ""
}

func SetUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, UserIDKey, userID)
}

func GetUserID(ctx context.Context) string {
	if id, ok := ctx.Value(UserIDKey).(string); ok {
		return id
	}
	return ""
}

type StructuredLogger struct {
	logger *slog.Logger
}

func NewStructuredLogger(logger *slog.Logger) *StructuredLogger {
	return &StructuredLogger{logger: logger}
}

func (l *StructuredLogger) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		requestID := GetRequestID(r.Context())
		tenantID := r.Header.Get("X-Tenant")
		if tenantID == "" {
			tenantID = r.FormValue("sip_auth_realm")
		}

		ctx := SetTenantID(r.Context(), tenantID)
		r = r.WithContext(ctx)

		rw := newResponseWriter(w)
		next.ServeHTTP(rw, r)

		duration := time.Since(start)

		l.logger.Info("Request completed",
			"request_id", requestID,
			"tenant_id", tenantID,
			"method", r.Method,
			"path", r.URL.Path,
			"status", rw.statusCode,
			"duration_ms", duration.Milliseconds(),
			"remote_addr", r.RemoteAddr,
		)
	})
}

func LogWithContext(ctx context.Context, level slog.Level, msg string, args ...any) {
	requestID := GetRequestID(ctx)
	tenantID := GetTenantID(ctx)
	userID := GetUserID(ctx)

	baseArgs := []any{
		"request_id", requestID,
		"tenant_id", tenantID,
	}
	if userID != "" {
		baseArgs = append(baseArgs, "user_id", userID)
	}
	baseArgs = append(baseArgs, args...)

	slog.Log(ctx, level, msg, baseArgs...)
}

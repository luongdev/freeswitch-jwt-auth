package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	RequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "fsauth_requests_total",
			Help: "Total number of requests",
		},
		[]string{"endpoint", "method", "status", "tenant"},
	)

	RequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "fsauth_request_duration_seconds",
			Help:    "Request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"endpoint", "method", "tenant"},
	)

	ProviderLatency = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "fsauth_provider_latency_seconds",
			Help:    "Provider call latency in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"provider_type", "operation", "tenant"},
	)

	ErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "fsauth_errors_total",
			Help: "Total number of errors",
		},
		[]string{"endpoint", "error_type", "tenant"},
	)

	ActiveRequests = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "fsauth_active_requests",
			Help: "Number of active requests",
		},
	)

	JWKSCacheHits = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "fsauth_jwks_cache_hits_total",
			Help: "Total number of JWKS cache hits",
		},
	)

	JWKSCacheMisses = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "fsauth_jwks_cache_misses_total",
			Help: "Total number of JWKS cache misses",
		},
	)
)

func Handler() http.Handler {
	return promhttp.Handler()
}

func RecordRequest(endpoint, method, status, tenant string, duration time.Duration) {
	RequestsTotal.WithLabelValues(endpoint, method, status, tenant).Inc()
	RequestDuration.WithLabelValues(endpoint, method, tenant).Observe(duration.Seconds())
}

func RecordProviderLatency(providerType, operation, tenant string, duration time.Duration) {
	ProviderLatency.WithLabelValues(providerType, operation, tenant).Observe(duration.Seconds())
}

func RecordError(endpoint, errorType, tenant string) {
	ErrorsTotal.WithLabelValues(endpoint, errorType, tenant).Inc()
}

func IncActiveRequests() {
	ActiveRequests.Inc()
}

func DecActiveRequests() {
	ActiveRequests.Dec()
}

func RecordJWKSCacheHit() {
	JWKSCacheHits.Inc()
}

func RecordJWKSCacheMiss() {
	JWKSCacheMisses.Inc()
}

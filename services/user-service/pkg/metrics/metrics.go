package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type Metrics struct {
	HTTPRequestsTotal   *prometheus.CounterVec
	HTTPRequestDuration *prometheus.HistogramVec
	ActiveConnections   prometheus.Gauge
	DBQueryDuration     *prometheus.HistogramVec
	CacheHits           *prometheus.CounterVec
	KafkaMessagesTotal  *prometheus.CounterVec
}

func New(subsystem string) *Metrics {
	return &Metrics{
		HTTPRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "ecommerce",
				Subsystem: subsystem,
				Name:      "http_requests_total",
				Help:      "Total HTTP requests",
			},
			[]string{"method", "path", "status"},
		),
		HTTPRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: "ecommerce",
				Subsystem: subsystem,
				Name:      "http_request_duration_seconds",
				Help:      "HTTP request duration in seconds",
				Buckets:   prometheus.DefBuckets,
			},
			[]string{"method", "path", "status"},
		),
		ActiveConnections: promauto.NewGauge(
			prometheus.GaugeOpts{
				Namespace: "ecommerce",
				Subsystem: subsystem,
				Name:      "active_connections",
				Help:      "Number of active HTTP connections",
			},
		),
		DBQueryDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: "ecommerce",
				Subsystem: subsystem,
				Name:      "db_query_duration_seconds",
				Help:      "Database query duration in seconds",
				Buckets:   []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0},
			},
			[]string{"operation", "table"},
		),
		CacheHits: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "ecommerce",
				Subsystem: subsystem,
				Name:      "cache_hits_total",
				Help:      "Total cache hits/misses",
			},
			[]string{"operation", "result"},
		),
		KafkaMessagesTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "ecommerce",
				Subsystem: subsystem,
				Name:      "kafka_messages_total",
				Help:      "Total Kafka messages produced/consumed",
			},
			[]string{"topic", "status"},
		),
	}
}

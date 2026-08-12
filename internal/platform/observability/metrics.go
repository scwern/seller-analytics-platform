package observability

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	HTTPDuration   *prometheus.HistogramVec
	HTTPErrors     *prometheus.CounterVec
	KafkaProcessed *prometheus.CounterVec
	KafkaErrors    *prometheus.CounterVec
}

func New(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		HTTPDuration:   prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "http_request_duration_seconds", Help: "HTTP request duration."}, []string{"method", "path"}),
		HTTPErrors:     prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_server_errors_total", Help: "HTTP 5xx responses."}, []string{"method", "path"}),
		KafkaProcessed: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "kafka_messages_processed_total", Help: "Processed Kafka messages."}, []string{"topic"}),
		KafkaErrors:    prometheus.NewCounterVec(prometheus.CounterOpts{Name: "kafka_processing_errors_total", Help: "Kafka processing errors."}, []string{"topic"}),
	}
	reg.MustRegister(m.HTTPDuration, m.HTTPErrors, m.KafkaProcessed, m.KafkaErrors)
	return m
}

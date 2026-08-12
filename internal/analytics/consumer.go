package analytics

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/learning/seller-analytics-platform/internal/platform/event"
	"github.com/learning/seller-analytics-platform/internal/platform/observability"
	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader  *kafka.Reader
	repo    Repository
	log     *slog.Logger
	metrics *observability.Metrics
}

func NewConsumer(brokers []string, group string, repo Repository, log *slog.Logger, metrics *observability.Metrics) *Consumer {
	return &Consumer{reader: kafka.NewReader(kafka.ReaderConfig{Brokers: brokers, GroupID: group, GroupTopics: []string{event.OrderCreated, event.OrderCancelled, event.StockChanged}, MinBytes: 1, MaxBytes: 10e6}), repo: repo, log: log, metrics: metrics}
}
func (c *Consumer) Run(ctx context.Context) error {
	for {
		m, err := c.reader.FetchMessage(ctx)
		if err != nil {
			return err
		}
		var e event.Envelope
		if err := json.Unmarshal(m.Value, &e); err != nil {
			c.metrics.KafkaErrors.WithLabelValues(m.Topic).Inc()
			c.log.Error("invalid kafka event", "topic", m.Topic, "error", err)
			continue
		}
		if err := c.repo.Apply(ctx, e); err != nil {
			c.metrics.KafkaErrors.WithLabelValues(m.Topic).Inc()
			c.log.Error("kafka event processing failed", "topic", m.Topic, "event_id", e.EventID, "error", err)
			continue
		}
		if err := c.reader.CommitMessages(ctx, m); err != nil {
			return err
		}
		c.metrics.KafkaProcessed.WithLabelValues(m.Topic).Inc()
	}
}
func (c *Consumer) Close() error { return c.reader.Close() }

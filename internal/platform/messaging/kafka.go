package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/learning/seller-analytics-platform/internal/platform/event"
	"github.com/segmentio/kafka-go"
)

type Publisher interface {
	Publish(context.Context, event.Envelope) error
}

type KafkaPublisher struct{ writers map[string]*kafka.Writer }

func NewKafkaPublisher(brokers []string, topics ...string) *KafkaPublisher {
	writers := make(map[string]*kafka.Writer, len(topics))
	for _, topic := range topics {
		writers[topic] = &kafka.Writer{Addr: kafka.TCP(brokers...), Topic: topic, Balancer: &kafka.Hash{}, RequiredAcks: kafka.RequireAll, WriteTimeout: 5 * time.Second}
	}
	return &KafkaPublisher{writers: writers}
}

func (p *KafkaPublisher) Publish(ctx context.Context, e event.Envelope) error {
	w, ok := p.writers[e.EventType]
	if !ok {
		return fmt.Errorf("unsupported event type %q", e.EventType)
	}
	value, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("marshal envelope: %w", err)
	}
	if err := w.WriteMessages(ctx, kafka.Message{Key: []byte(e.SellerID), Value: value, Time: e.OccurredAt}); err != nil {
		return fmt.Errorf("publish %s: %w", e.EventType, err)
	}
	return nil
}

func (p *KafkaPublisher) Close() error {
	for _, writer := range p.writers {
		if err := writer.Close(); err != nil {
			return err
		}
	}
	return nil
}

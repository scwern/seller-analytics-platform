package event

import (
	"encoding/json"
	"fmt"
	"time"
)

const (
	OrderCreated   = "order.created.v1"
	OrderCancelled = "order.cancelled.v1"
	StockChanged   = "stock.changed.v1"
)

type Envelope struct {
	EventID    string          `json:"event_id"`
	EventType  string          `json:"event_type"`
	Version    int             `json:"version"`
	OccurredAt time.Time       `json:"occurred_at"`
	SellerID   string          `json:"seller_id"`
	Payload    json.RawMessage `json:"payload"`
}

func New(id, kind, sellerID string, payload any) (Envelope, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return Envelope{}, fmt.Errorf("marshal event payload: %w", err)
	}
	return Envelope{EventID: id, EventType: kind, Version: 1, OccurredAt: time.Now().UTC(), SellerID: sellerID, Payload: raw}, nil
}

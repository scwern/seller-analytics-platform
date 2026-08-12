package order

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/learning/seller-analytics-platform/internal/platform/event"
	"github.com/learning/seller-analytics-platform/internal/platform/identity"
	"github.com/learning/seller-analytics-platform/internal/platform/messaging"
)

var ErrInvalidOrder = errors.New("invalid order")

type Service struct {
	repo   Repository
	events messaging.Publisher
	now    func() time.Time
}

func NewService(repo Repository, events messaging.Publisher) *Service {
	return &Service{repo: repo, events: events, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) Create(ctx context.Context, sellerID string, items []Item) (Order, error) {
	if sellerID == "" || len(items) == 0 {
		return Order{}, ErrInvalidOrder
	}
	var total int64
	for _, item := range items {
		if item.ProductID == "" || item.Quantity <= 0 || item.PriceCents < 0 {
			return Order{}, ErrInvalidOrder
		}
		total += int64(item.Quantity) * item.PriceCents
	}
	now := s.now()
	o := Order{ID: identity.New(), SellerID: sellerID, Status: "created", TotalCents: total, Items: items, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.Create(ctx, o); err != nil {
		return Order{}, err
	}
	e, err := event.New(identity.New(), event.OrderCreated, sellerID, CreatedPayload{OrderID: o.ID, TotalCents: total, Items: items})
	if err != nil {
		return Order{}, err
	}
	if err := s.events.Publish(ctx, e); err != nil {
		return Order{}, fmt.Errorf("order persisted but event publish failed: %w", err)
	}
	return o, nil
}

func (s *Service) Cancel(ctx context.Context, id string) (Order, error) {
	if id == "" {
		return Order{}, ErrInvalidOrder
	}
	o, err := s.repo.Cancel(ctx, id)
	if err != nil {
		return Order{}, err
	}
	e, err := event.New(identity.New(), event.OrderCancelled, o.SellerID, CancelledPayload{OrderID: o.ID, TotalCents: o.TotalCents})
	if err != nil {
		return Order{}, err
	}
	if err := s.events.Publish(ctx, e); err != nil {
		return Order{}, fmt.Errorf("order cancelled but event publish failed: %w", err)
	}
	return o, nil
}

package stock

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/learning/seller-analytics-platform/internal/platform/event"
	"github.com/learning/seller-analytics-platform/internal/platform/identity"
	"github.com/learning/seller-analytics-platform/internal/platform/messaging"
)

var ErrInvalidStock = errors.New("invalid stock")

type Service struct {
	repo   Repository
	events messaging.Publisher
	now    func() time.Time
}

func NewService(repo Repository, events messaging.Publisher) *Service {
	return &Service{repo: repo, events: events, now: func() time.Time { return time.Now().UTC() }}
}
func (s *Service) Set(ctx context.Context, st Stock) (Stock, error) {
	if st.SellerID == "" || st.ProductID == "" || st.WarehouseID == "" || st.Quantity < 0 {
		return Stock{}, ErrInvalidStock
	}
	st.UpdatedAt = s.now()
	old, err := s.repo.Set(ctx, st)
	if err != nil {
		return Stock{}, err
	}
	e, err := event.New(identity.New(), event.StockChanged, st.SellerID, ChangedPayload{ProductID: st.ProductID, WarehouseID: st.WarehouseID, OldQuantity: old, NewQuantity: st.Quantity})
	if err != nil {
		return Stock{}, err
	}
	if err := s.events.Publish(ctx, e); err != nil {
		return Stock{}, fmt.Errorf("stock persisted but event publish failed: %w", err)
	}
	return st, nil
}

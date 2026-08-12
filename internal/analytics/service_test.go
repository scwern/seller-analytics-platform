package analytics

import (
	"context"
	"github.com/learning/seller-analytics-platform/internal/platform/event"
	"testing"
	"time"
)

type analyticsRepoStub struct{}

func (analyticsRepoStub) Apply(context.Context, event.Envelope) error { return nil }
func (analyticsRepoStub) Summary(context.Context, string, time.Time, time.Time) (Summary, error) {
	return Summary{OrdersCount: 7}, nil
}
func (analyticsRepoStub) Sales(context.Context, string, time.Time, time.Time) ([]DailySale, error) {
	return nil, nil
}
func (analyticsRepoStub) Stocks(context.Context, string, time.Time, int) (Page[StockItem], error) {
	return Page[StockItem]{}, nil
}
func TestSummaryRejectsReversedPeriod(t *testing.T) {
	svc := NewService(analyticsRepoStub{})
	now := time.Now()
	_, err := svc.Summary(context.Background(), "seller", now, now.Add(-time.Hour))
	if err != ErrInvalidRange {
		t.Fatalf("error=%v", err)
	}
}

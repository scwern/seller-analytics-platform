package order

import (
	"context"
	"github.com/learning/seller-analytics-platform/internal/platform/event"
	"testing"
)

type repoStub struct{ created Order }

func (r *repoStub) Create(_ context.Context, o Order) error           { r.created = o; return nil }
func (r *repoStub) Cancel(_ context.Context, _ string) (Order, error) { return Order{}, nil }

type publisherStub struct{ published event.Envelope }

func (p *publisherStub) Publish(_ context.Context, e event.Envelope) error {
	p.published = e
	return nil
}
func TestServiceCreateCalculatesTotalAndPublishes(t *testing.T) {
	repo := &repoStub{}
	publisher := &publisherStub{}
	svc := NewService(repo, publisher)
	got, err := svc.Create(context.Background(), "d34c1597-9be9-4f7b-b453-2870bed95f4d", []Item{{ProductID: "e3dd85e4-e71d-4160-85c9-2ad4b09bb232", Quantity: 3, PriceCents: 1250}})
	if err != nil {
		t.Fatal(err)
	}
	if got.TotalCents != 3750 {
		t.Fatalf("total=%d, want 3750", got.TotalCents)
	}
	if publisher.published.EventType != event.OrderCreated {
		t.Fatalf("event=%q", publisher.published.EventType)
	}
	if repo.created.ID == "" {
		t.Fatal("order ID was not generated")
	}
}
func TestServiceCreateRejectsInvalidItem(t *testing.T) {
	svc := NewService(&repoStub{}, &publisherStub{})
	_, err := svc.Create(context.Background(), "seller", []Item{{ProductID: "product", Quantity: 0, PriceCents: 1}})
	if err != ErrInvalidOrder {
		t.Fatalf("error=%v, want ErrInvalidOrder", err)
	}
}

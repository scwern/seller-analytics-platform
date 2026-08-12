package order

import (
	"bytes"
	"context"
	"github.com/learning/seller-analytics-platform/internal/platform/event"
	"net/http"
	"net/http/httptest"
	"testing"
)

type httpRepoStub struct{}

func (httpRepoStub) Create(context.Context, Order) error           { return nil }
func (httpRepoStub) Cancel(context.Context, string) (Order, error) { return Order{}, nil }

type httpPublisherStub struct{}

func (httpPublisherStub) Publish(context.Context, event.Envelope) error { return nil }
func TestHTTPHandlerCreateValidation(t *testing.T) {
	h := NewHTTPHandler(NewService(httpRepoStub{}, httpPublisherStub{}))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewBufferString(`{"seller_id":"x","unknown":1}`))
	rec := httptest.NewRecorder()
	h.Create(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("content-type=%q", got)
	}
}

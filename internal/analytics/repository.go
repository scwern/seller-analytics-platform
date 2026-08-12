package analytics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/learning/seller-analytics-platform/internal/order"
	"github.com/learning/seller-analytics-platform/internal/platform/event"
	"time"
)

type Repository interface {
	Apply(context.Context, event.Envelope) error
	Summary(context.Context, string, time.Time, time.Time) (Summary, error)
	Sales(context.Context, string, time.Time, time.Time) ([]DailySale, error)
	Stocks(context.Context, string, time.Time, int) (Page[StockItem], error)
}
type PostgresRepository struct{ db *pgxpool.Pool }

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository { return &PostgresRepository{db: db} }
func (r *PostgresRepository) Apply(ctx context.Context, e event.Envelope) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin analytics event: %w", err)
	}
	defer tx.Rollback(ctx)
	var inserted bool
	err = tx.QueryRow(ctx, `INSERT INTO processed_events(consumer,event_id) VALUES('analytics-service',$1) ON CONFLICT DO NOTHING RETURNING true`, e.EventID).Scan(&inserted)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("mark event processed: %w", err)
	}
	switch e.EventType {
	case event.OrderCreated:
		var p order.CreatedPayload
		if err := json.Unmarshal(e.Payload, &p); err != nil {
			return fmt.Errorf("decode created payload: %w", err)
		}
		var items int64
		for _, i := range p.Items {
			items += int64(i.Quantity)
		}
		_, err = tx.Exec(ctx, `INSERT INTO seller_daily_stats(seller_id,day,orders_count,sold_items,revenue_cents) VALUES($1,$2,1,$3,$4) ON CONFLICT(seller_id,day) DO UPDATE SET orders_count=seller_daily_stats.orders_count+1,sold_items=seller_daily_stats.sold_items+EXCLUDED.sold_items,revenue_cents=seller_daily_stats.revenue_cents+EXCLUDED.revenue_cents,updated_at=now()`, e.SellerID, e.OccurredAt, items, p.TotalCents)
	case event.OrderCancelled:
		var p order.CancelledPayload
		if err := json.Unmarshal(e.Payload, &p); err != nil {
			return fmt.Errorf("decode cancelled payload: %w", err)
		}
		_, err = tx.Exec(ctx, `INSERT INTO seller_daily_stats(seller_id,day,cancelled_orders) VALUES($1,$2,1) ON CONFLICT(seller_id,day) DO UPDATE SET cancelled_orders=seller_daily_stats.cancelled_orders+1,updated_at=now()`, e.SellerID, e.OccurredAt)
	case event.StockChanged:
		return tx.Commit(ctx)
	default:
		return fmt.Errorf("unsupported event type %q", e.EventType)
	}
	if err != nil {
		return fmt.Errorf("apply analytics event: %w", err)
	}
	return tx.Commit(ctx)
}
func (r *PostgresRepository) Summary(ctx context.Context, seller string, from, to time.Time) (Summary, error) {
	var s Summary
	err := r.db.QueryRow(ctx, `SELECT COALESCE(sum(orders_count),0),COALESCE(sum(sold_items),0),COALESCE(sum(revenue_cents),0),COALESCE(sum(cancelled_orders),0) FROM seller_daily_stats WHERE seller_id=$1 AND day BETWEEN $2 AND $3`, seller, from, to).Scan(&s.OrdersCount, &s.SoldItems, &s.RevenueCents, &s.CancelledOrders)
	return s, err
}
func (r *PostgresRepository) Sales(ctx context.Context, seller string, from, to time.Time) ([]DailySale, error) {
	rows, err := r.db.Query(ctx, `SELECT day,orders_count,sold_items,revenue_cents FROM seller_daily_stats WHERE seller_id=$1 AND day BETWEEN $2 AND $3 ORDER BY day`, seller, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]DailySale, 0)
	for rows.Next() {
		var v DailySale
		if err := rows.Scan(&v.Day, &v.OrdersCount, &v.SoldItems, &v.RevenueCents); err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, rows.Err()
}
func (r *PostgresRepository) Stocks(ctx context.Context, seller string, cursor time.Time, limit int) (Page[StockItem], error) {
	rows, err := r.db.Query(ctx, `SELECT product_id,warehouse_id,quantity,updated_at FROM stocks WHERE seller_id=$1 AND updated_at<$2 ORDER BY updated_at DESC LIMIT $3`, seller, cursor, limit+1)
	if err != nil {
		return Page[StockItem]{}, err
	}
	defer rows.Close()
	items := make([]StockItem, 0, limit+1)
	for rows.Next() {
		var v StockItem
		if err := rows.Scan(&v.ProductID, &v.WarehouseID, &v.Quantity, &v.UpdatedAt); err != nil {
			return Page[StockItem]{}, err
		}
		items = append(items, v)
	}
	page := Page[StockItem]{Items: items}
	if len(items) > limit {
		page.NextCursor = items[limit-1].UpdatedAt.Format(time.RFC3339Nano)
		page.Items = items[:limit]
	}
	return page, rows.Err()
}

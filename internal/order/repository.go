package order

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/learning/seller-analytics-platform/internal/platform/httpx"
)

type Repository interface {
	Create(context.Context, Order) error
	Cancel(context.Context, string) (Order, error)
}
type PostgresRepository struct{ db *pgxpool.Pool }

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository { return &PostgresRepository{db: db} }

func (r *PostgresRepository) Create(ctx context.Context, o Order) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin create order: %w", err)
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `INSERT INTO orders (id,seller_id,status,total_cents,created_at,updated_at) VALUES ($1,$2,$3,$4,$5,$6)`, o.ID, o.SellerID, o.Status, o.TotalCents, o.CreatedAt, o.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert order: %w", err)
	}
	for _, item := range o.Items {
		_, err = tx.Exec(ctx, `INSERT INTO order_items (order_id,product_id,seller_id,quantity,price_cents) VALUES ($1,$2,$3,$4,$5)`, o.ID, item.ProductID, o.SellerID, item.Quantity, item.PriceCents)
		if err != nil {
			return fmt.Errorf("insert order item: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit create order: %w", err)
	}
	return nil
}

func (r *PostgresRepository) Cancel(ctx context.Context, id string) (Order, error) {
	var o Order
	err := r.db.QueryRow(ctx, `UPDATE orders SET status='cancelled',updated_at=now() WHERE id=$1 AND status<>'cancelled' RETURNING id,seller_id,status,total_cents,created_at,updated_at`, id).Scan(&o.ID, &o.SellerID, &o.Status, &o.TotalCents, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, httpx.ErrNotFound
	}
	if err != nil {
		return Order{}, fmt.Errorf("cancel order: %w", err)
	}
	return o, nil
}

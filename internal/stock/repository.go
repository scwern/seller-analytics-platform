package stock

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Set(context.Context, Stock) (int64, error)
}
type PostgresRepository struct{ db *pgxpool.Pool }

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository { return &PostgresRepository{db: db} }
func (r *PostgresRepository) Set(ctx context.Context, s Stock) (int64, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin stock update: %w", err)
	}
	defer tx.Rollback(ctx)
	var old int64
	err = tx.QueryRow(ctx, `SELECT quantity FROM stocks WHERE product_id=$1 AND warehouse_id=$2 FOR UPDATE`, s.ProductID, s.WarehouseID).Scan(&old)
	if errors.Is(err, pgx.ErrNoRows) {
		old = 0
	} else if err != nil {
		return 0, fmt.Errorf("select current stock: %w", err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO stocks(seller_id,product_id,warehouse_id,quantity,updated_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT(product_id,warehouse_id) DO UPDATE SET quantity=EXCLUDED.quantity,updated_at=EXCLUDED.updated_at`, s.SellerID, s.ProductID, s.WarehouseID, s.Quantity, s.UpdatedAt)
	if err != nil {
		return 0, fmt.Errorf("upsert stock: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit stock: %w", err)
	}
	return old, nil
}

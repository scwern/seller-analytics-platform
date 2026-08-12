//go:build integration

package order

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/learning/seller-analytics-platform/internal/platform/identity"
	"os"
	"testing"
	"time"
)

func TestPostgresRepositoryCreate(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN is not set")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var seller, product string
	if err := db.QueryRow(ctx, `INSERT INTO sellers(name) VALUES('integration seller') RETURNING id`).Scan(&seller); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `INSERT INTO products(seller_id,sku,name,price_cents) VALUES($1,$2,'test',100) RETURNING id`, seller, identity.New()).Scan(&product); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Exec(ctx, `DELETE FROM sellers WHERE id=$1`, seller) })
	now := time.Now().UTC()
	o := Order{ID: identity.New(), SellerID: seller, Status: "created", TotalCents: 200, CreatedAt: now, UpdatedAt: now, Items: []Item{{ProductID: product, Quantity: 2, PriceCents: 100}}}
	if err := NewPostgresRepository(db).Create(ctx, o); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM order_items WHERE order_id=$1`, o.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("items=%d", count)
	}
}

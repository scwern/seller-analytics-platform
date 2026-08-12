package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"os"
)

func main() {
	sellers := flag.Int("sellers", 10, "seller count")
	products := flag.Int("products", 500, "total product count")
	orders := flag.Int("orders", 10000, "order count")
	days := flag.Int("days", 90, "history in days")
	flag.Parse()
	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		dsn = "postgres://app:app@localhost:5432/seller_platform?sslmode=disable"
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	tx, err := db.Begin(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer tx.Rollback(ctx)
	queries := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO sellers(id,name) SELECT gen_random_uuid(),'Seller '||g FROM generate_series(1,$1) g ON CONFLICT DO NOTHING`, []any{*sellers}},
		{`INSERT INTO warehouses(id,code,name) SELECT gen_random_uuid(),'WH-'||g,'Warehouse '||g FROM generate_series(1,5) g ON CONFLICT(code) DO NOTHING`, nil},
		{`WITH s AS (SELECT id,row_number() over() rn FROM sellers), n AS (SELECT g,1+((g-1)%$1) rn FROM generate_series(1,$2) g) INSERT INTO products(id,seller_id,sku,name,price_cents) SELECT gen_random_uuid(),s.id,'SKU-'||n.g,'Product '||n.g,100+floor(random()*20000)::bigint FROM n JOIN s USING(rn) ON CONFLICT DO NOTHING`, []any{*sellers, *products}},
		{`WITH p AS (SELECT id,seller_id,row_number() over() rn FROM products), n AS (SELECT g,1+floor(random()*GREATEST($1,1))::int rn FROM generate_series(1,$2) g), made AS (INSERT INTO orders(id,seller_id,status,total_cents,created_at,updated_at) SELECT gen_random_uuid(),p.seller_id,(ARRAY['created','paid','paid','paid','cancelled'])[1+floor(random()*5)::int]::order_status,0,now()-(random()*$3||' days')::interval,now() FROM n JOIN p USING(rn) RETURNING id,seller_id,created_at) INSERT INTO order_items(order_id,product_id,seller_id,quantity,price_cents) SELECT m.id,p.id,m.seller_id,1+floor(random()*5)::int,p.price_cents FROM made m JOIN LATERAL (SELECT id,price_cents FROM products WHERE seller_id=m.seller_id ORDER BY random() LIMIT 1) p ON true`, []any{*products, *orders, *days}},
		{`UPDATE orders o SET total_cents=x.total,updated_at=o.created_at FROM (SELECT order_id,sum(quantity*price_cents) total FROM order_items GROUP BY order_id)x WHERE o.id=x.order_id`, nil},
		{`INSERT INTO stocks(seller_id,product_id,warehouse_id,quantity,updated_at) SELECT p.seller_id,p.id,w.id,floor(random()*500)::bigint,now() FROM products p CROSS JOIN warehouses w ON CONFLICT DO NOTHING`, nil},
		{`INSERT INTO seller_daily_stats(seller_id,day,orders_count,sold_items,revenue_cents,cancelled_orders) SELECT o.seller_id,o.created_at::date,count(*) FILTER(WHERE status<>'cancelled'),COALESCE(sum(i.quantity) FILTER(WHERE status<>'cancelled'),0),COALESCE(sum(i.quantity*i.price_cents) FILTER(WHERE status<>'cancelled'),0),count(*) FILTER(WHERE status='cancelled') FROM orders o JOIN order_items i ON i.order_id=o.id GROUP BY o.seller_id,o.created_at::date ON CONFLICT(seller_id,day) DO UPDATE SET orders_count=EXCLUDED.orders_count,sold_items=EXCLUDED.sold_items,revenue_cents=EXCLUDED.revenue_cents,cancelled_orders=EXCLUDED.cancelled_orders`, nil},
	}
	for _, q := range queries {
		if _, err := tx.Exec(ctx, q.sql, q.args...); err != nil {
			log.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("seed complete: sellers=%d products=%d orders=%d days=%d\n", *sellers, *products, *orders, *days)
}

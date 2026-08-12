package analytics

import "time"

type Summary struct {
	OrdersCount     int64 `json:"orders_count"`
	SoldItems       int64 `json:"sold_items"`
	RevenueCents    int64 `json:"revenue_cents"`
	CancelledOrders int64 `json:"cancelled_orders"`
}
type DailySale struct {
	Day          time.Time `json:"day"`
	OrdersCount  int64     `json:"orders_count"`
	SoldItems    int64     `json:"sold_items"`
	RevenueCents int64     `json:"revenue_cents"`
}
type StockItem struct {
	ProductID   string    `json:"product_id"`
	WarehouseID string    `json:"warehouse_id"`
	Quantity    int64     `json:"quantity"`
	UpdatedAt   time.Time `json:"updated_at"`
}
type Page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
}

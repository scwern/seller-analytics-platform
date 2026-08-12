package order

import "time"

type Item struct {
	ProductID  string `json:"product_id"`
	Quantity   int    `json:"quantity"`
	PriceCents int64  `json:"price_cents"`
}
type Order struct {
	ID         string    `json:"id"`
	SellerID   string    `json:"seller_id"`
	Status     string    `json:"status"`
	TotalCents int64     `json:"total_cents"`
	Items      []Item    `json:"items"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
type CreatedPayload struct {
	OrderID    string `json:"order_id"`
	TotalCents int64  `json:"total_cents"`
	Items      []Item `json:"items"`
}
type CancelledPayload struct {
	OrderID    string `json:"order_id"`
	TotalCents int64  `json:"total_cents"`
}

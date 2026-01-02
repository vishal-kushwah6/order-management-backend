package models

import "time"

// CREATE TABLE orders (
//     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
//     user_id UUID NOT NULL REFERENCES users(id),
//     status order_status NOT NULL DEFAULT 'pending', -- Now using the ENUM
//     total_amount DECIMAL(12,2) NOT NULL CHECK (total_amount >= 0),
//     created_at TIMESTAMP DEFAULT now()
// );

// CREATE TABLE order_items (
//     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
//     order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
//     product_id UUID NOT NULL REFERENCES products(id),
//     quantity INT NOT NULL CHECK (quantity > 0),
//     price_at_purchase DECIMAL(12,2) NOT NULL CHECK (price_at_purchase >= 0)
// );

type Order struct {
	ID          string      `db:"id" json:"id"`
	UserID      string      `db:"user_id" json:"user_id"`
	Status      OrderStatus `db:"status" json:"status"`
	TotalAmount float64     `db:"total_amount" json:"total_amount"`
	CreatedAt   time.Time   `db:"created_at" json:"created_at"`
}

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusDelivered OrderStatus = "delivered"
	OrderStatusCancelled OrderStatus = "cancelled"
)

type OrderItem struct {
	ID              string  `db:"id" json:"id"`
	OrderID         string  `db:"order_id" json:"order_id"`
	ProductID       string  `db:"product_id" json:"product_id"`
	Quantity        int     `db:"quantity" json:"quantity"`
	PriceAtPurchase float64 `db:"price_at_purchase" json:"price_at_purchase"`
}

func (s OrderStatus) IsValid() bool {
	switch s {
	case OrderStatusPending,
		OrderStatusDelivered,
		OrderStatusCancelled:
		return true
	default:
		return false
	}
}

func (s OrderStatus) CanTransitionTo(next OrderStatus) bool {
	switch s {
	case OrderStatusPending:
		return next == OrderStatusDelivered || next == OrderStatusCancelled
	case OrderStatusDelivered, OrderStatusCancelled:
		return false
	default:
		return false
	}
}

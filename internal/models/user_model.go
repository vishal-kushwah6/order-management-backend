package models

import (
	"time"
)

// CREATE TABLE users(
//    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
//    name VARCHAR(255),
//    email VARCHAR(255) UNIQUE NOT NULL,
//    password VARCHAR(255) NOT NULL,
//    created_at TIMESTAMP DEFAULT now()
// );

// CREATE UNIQUE INDEX idx_users_email ON users(email);
// -- addresses
// CREATE INDEX idx_addresses_user ON addresses(user_id);
// -- products
// CREATE INDEX idx_products_category ON products(category_id);
// CREATE INDEX idx_products_created ON products(created_at);
// CREATE INDEX idx_products_price ON products(price);
// -- orders
// CREATE INDEX idx_orders_user_created ON orders(user_id, created_at);
// CREATE INDEX idx_orders_status ON orders(status);
// -- order_items
// CREATE INDEX idx_order_items_order ON order_items(order_id);
// CREATE INDEX idx_order_items_product ON order_items(product_id);
// CREATE INDEX idx_orders_created_id
// ON orders (created_at DESC, id DESC);
// CREATE INDEX idx_products_category_created
// ON products (category_id, created_at DESC, id DESC);

// CREATE INDEX idx_products_price
// ON products (price);

// CREATE INDEX idx_products_created_id
// ON products (created_at DESC, id DESC);

type User struct {
	ID        string    `db:"id" json:"id"`
	Name      string    `db:"name" json:"name"`
	Email     string    `db:"email" json:"email"`
	Password  string    `db:"password" json:"-"`
	Role      Role      `db:"role" json:"role"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

func (r Role) IsValid() bool {
	return r == RoleAdmin || r == RoleUser
}

func (r Role) IsAdmin() bool {
	return r == RoleAdmin
}

// CREATE TYPE payment_status AS ENUM ('pending', 'completed', 'failed', 'refunded');

// CREATE TABLE payments (
//     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
//     order_id UUID UNIQUE NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
//     amount DECIMAL(12,2) NOT NULL CHECK (amount > 0),
//     status payment_status NOT NULL DEFAULT 'pending',
//     paid_at TIMESTAMP
// );

type Payment struct {
	ID      string        `db:"id" json:"id"`
	OrderID string        `db:"order_id" json:"order_id"`
	Amount  float64       `db:"amount" json:"amount"`
	Status  PaymentStatus `db:"status" json:"status"`
	PaidAt  *time.Time    `db:"paid_at" json:"paid_at,omitempty"`
}

type PaymentStatus string

const (
	PaymentPending   PaymentStatus = "pending"
	PaymentCompleted PaymentStatus = "completed"
	PaymentRefunded  PaymentStatus = "refunded"
)

func (s PaymentStatus) IsValid() bool {
	switch s {
	case PaymentPending, PaymentCompleted, PaymentRefunded:
		return true
	default:
		return false
	}
}

func (s PaymentStatus) CanTransitionTo(next PaymentStatus) bool {
	switch s {
	case PaymentPending:
		return next == PaymentCompleted
	case PaymentCompleted:
		return next == PaymentRefunded
	default:
		return false
	}
}

type Address struct {
	ID     string `json:"id" db:"id"`
	UserId string `json:"user_id" db:"user_id"`
	City   string `json:"city" db:"city"`
}

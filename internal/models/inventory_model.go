package models

import "time"

// CREATE TABLE categories (
// id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
// name VARCHAR(200) UNIQUE NOT NULL
// );

// CREATE TABLE inventory(
//  product_id UUID PRIMARY KEY REFERENCES products(id),
//  stock int NOTNU
// )

type Category struct {
	ID   string `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}

type Inventory struct {
	ProductID string `json:"product_id" db:"product_id"`
	Stock     int    `json:"stock" db:"stock"`
}

type Product struct {
	ID         string    `json:"id" db:"id"`
	Name       string    `json:"name" db:"name"`
	CategoryID string    `json:"category_id" db:"category_id"`
	Price      float64   `json:"price" db:"price"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type ProductWithSC struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Category  string    `json:"category_id" db:"category_name"`
	Price     float64   `json:"price" db:"price"`
	Stock     int       `json:"stock" db:"stock"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

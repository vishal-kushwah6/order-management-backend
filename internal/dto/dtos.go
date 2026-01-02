package dto

import (
	"orderManagement/internal/models"
	cursor "orderManagement/pkg"
)

type ProductFilter struct {
	CategoryIDs []string
	MinPrice    *float64
	MaxPrice    *float64
	Sort        string
	Limit       int
	Cursor      *cursor.ProductCursor
}

type UserDetial struct {
	UserId string
	Role   models.Role
}

type UpdateRole struct {
	Email string      `json:"email" validate:"required,email"`
	Role  models.Role `json:"role" validate:"required" `
}

type OrderWithOI struct {
	ID             string           `json:"id"`
	TotalAmount    int              `json:"total_amount"`
	OrderedProduct []OrderedProduct `json:"ordered_product"`
}

type OrderedProduct struct {
	ProductID       string  `json:"product_id"`
	Name            string  `json:"name"`
	PriceAtPurchase float64 `json:"price_at_purchase"`
	Quantity        int     `json:"quantity"`
}

type ProductWithPS struct {
	ProductId string  `db:"product_id"`
	Price     float64 `db:"price"`
	Stock     int     `db:"stock"`
}

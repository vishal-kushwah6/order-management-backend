package dto

type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=3"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,hasnumber,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type AddAddressReq struct {
	City string `json:"city" validate:"required"`
}

type CategoryReq struct {
	Name string `json:"name" validate:"required"`
}

type CreateProductReq struct {
	Name       string  `json:"name" validate:"required"`
	CategoryId string  `json:"category_id" validate:"required"`
	Price      float64 `json:"price" validate:"required,min=0"`
	Stock      int     `json:"stock" validate:"required,min=0"`
}

type UpdateStock struct {
	ProductId string    `json:"product_id" validate:"required"`
	Stock     int       `json:"stock" validate:"required,min=0"`
	Operation Operation `json:"operation" validate:"required"`
}

type Operation string

const (
	Add       Operation = "addition"
	Substract Operation = "substraction"
)

type PlaceOrderRequest struct {
	Items []OrderItemInput `json:"items" validate:"required,min=1"`
}

type OrderItemInput struct {
	ProductID string `json:"product_id" validate:"required"`
	Quantity  int    `json:"quantity" validate:"required"`
}

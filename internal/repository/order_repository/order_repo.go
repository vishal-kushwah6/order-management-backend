package orderrepository

import (
	"context"
	"orderManagement/internal/models"
)

type OrderRepository interface {
	CreateOrder(ctx context.Context, order *models.Order) error
	GetUserOrders(ctx context.Context, user_id string) ([]models.Order, error)

	CreateOrderItem(ctx context.Context, orderItem *models.OrderItem) error
	GetUserOrderItems(ctx context.Context, user_id string) ([]*models.OrderItem, error)
}

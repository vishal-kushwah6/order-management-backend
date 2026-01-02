package orderrepository

import (
	"context"
	database "orderManagement/internal/Database"
	"orderManagement/internal/models"
)

type OrderRepo struct {
	DB database.DBTX
}

func NewOrderRepo(DB database.DBTX) OrderRepository {
	return &OrderRepo{
		DB: DB,
	}
}

func (r *OrderRepo) CreateOrder(ctx context.Context, order *models.Order) error {
	query := `INSERT INTO orders(user_id,total_amount,status)
				VALUES($1,$2,$3)
				RETURNING id,created_at`

	return r.DB.QueryRowxContext(ctx, query, order.UserID, order.TotalAmount, order.Status).Scan(&order.ID, &order.CreatedAt)
}
func (r *OrderRepo) GetUserOrders(ctx context.Context, user_id string) ([]models.Order, error) {
	query := `SELECT id,user_id,status,total_amount,created_at
				FROM orders
				WHERE user_id = $1`

	var order []models.Order
	err := r.DB.SelectContext(ctx, &order, query, user_id)
	return order, err
}

func (r *OrderRepo) CreateOrderItem(ctx context.Context, orderItem *models.OrderItem) error {
	query := `INSERT INTO order_items(order_id,product_id,quantity,price_at_purchase)
				VALUES($1,$2,$3,$4)
				RETURNING id`
	return r.DB.QueryRowxContext(ctx, query,
		orderItem.OrderID,
		orderItem.ProductID,
		orderItem.Quantity,
		orderItem.PriceAtPurchase,
	).Scan(&orderItem.ID)
}

func (r *OrderRepo) GetUserOrderItems(ctx context.Context, user_id string) ([]*models.OrderItem, error) {
	return []*models.OrderItem{}, nil
}

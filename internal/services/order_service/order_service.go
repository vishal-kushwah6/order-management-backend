package orderservice

import (
	"context"
	"errors"
	database "orderManagement/internal/Database"
	"orderManagement/internal/dto"
	"orderManagement/internal/models"
	"orderManagement/internal/repository"
)

type OrderService struct {
	Repository repository.RepositoryManger
	PG         database.Postgres
}

func NewOrderService(repo repository.RepositoryManger, pg database.Postgres) OrderService {
	return OrderService{
		Repository: repo,
		PG:         pg,
	}
}

func (s *OrderService) PlaceOrder(ctx context.Context, user_id string, req dto.PlaceOrderRequest) (float64, error) {

	productsId := make([]string, 0, len(req.Items))

	for _, i := range req.Items {
		productsId = append(productsId, i.ProductID)
	}
	products, err := s.Repository.InventoryRepo.GetProductsByIds(ctx, productsId)

	if err != nil {

		return 0, err
	}

	if len(productsId) != len(products) {
		return 0, errors.New("Products not found")
	}

	TotalAmount := 0.0

	for _, i := range req.Items {
		product := products[i.ProductID]
		if product.Stock < i.Quantity {
			return 0, errors.New("Insufficient stock")
		}
		productPrice := product.Price * float64(i.Quantity)
		TotalAmount += productPrice

	}

	return TotalAmount, s.PG.WithTx(ctx, func(tx database.DBTX) error {

		repo := repository.NewRepository(tx)

		order := models.Order{
			UserID:      user_id,
			Status:      "pending",
			TotalAmount: TotalAmount,
		}
		err := repo.OrderRepo.CreateOrder(ctx, &order)
		if err != nil {
			return err
		}

		for _, i := range req.Items {
			product := products[i.ProductID]
			orderItem := models.OrderItem{
				OrderID:         order.ID,
				ProductID:       i.ProductID,
				Quantity:        i.Quantity,
				PriceAtPurchase: product.Price,
			}
			err := repo.OrderRepo.CreateOrderItem(ctx, &orderItem)
			if err != nil {
				return err
			}
			updatedstock := product.Stock - i.Quantity
			inventory := models.Inventory{
				ProductID: i.ProductID,
				Stock:     updatedstock,
			}
			err = repo.InventoryRepo.UpdateStock(ctx, &inventory)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

package inventoryrepo

import (
	"context"
	"orderManagement/internal/dto"
	"orderManagement/internal/models"
	cursor "orderManagement/pkg"
)

type InventoryRepository interface {
	CreateCategory(ctx context.Context, category string) error
	GetAllCategories(ctx context.Context) ([]*models.Category, error)

	CreateProduct(ctx context.Context, product *models.Product) error
	GetProduct(ctx context.Context, product_id string) (*models.ProductWithSC, error)
	GetProducts(
		ctx context.Context,
		f dto.ProductFilter,
	) ([]models.ProductWithSC, *cursor.ProductCursor, error)
	GetProductsByIds(ctx context.Context, productIds []string) (map[string]dto.ProductWithPS, error)
	UpdateStock(ctx context.Context, stock *models.Inventory) error
	InsertStock(ctx context.Context, inventory *models.Inventory) error
	GetStock(ctx context.Context, product_id string) (*models.Inventory, error)
}

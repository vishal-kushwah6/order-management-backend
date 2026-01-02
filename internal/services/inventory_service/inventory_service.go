package inventoryservice

import (
	"context"
	"errors"
	database "orderManagement/internal/Database"
	"orderManagement/internal/dto"
	"orderManagement/internal/models"
	"orderManagement/internal/repository"
	Cursor "orderManagement/pkg"
)

type InventoryService struct {
	Repository repository.RepositoryManger
	pg         *database.Postgres
}

func NewInventoryService(repository repository.RepositoryManger, pg *database.Postgres) *InventoryService {
	return &InventoryService{
		Repository: repository,
		pg:         pg,
	}
}

func (i *InventoryService) CreateCategory(ctx context.Context, category string) error {

	return i.Repository.InventoryRepo.CreateCategory(ctx, category)

}

func (i *InventoryService) GetAllCategories(ctx context.Context) ([]*models.Category, error) {
	categories, err := i.Repository.InventoryRepo.GetAllCategories(ctx)
	return categories, err
}

func (i *InventoryService) CreateProduct(ctx context.Context, req *dto.CreateProductReq) error {

	return i.pg.WithTx(ctx, func(tx database.DBTX) error {
		repos := repository.NewRepository(tx)
		product := models.Product{
			Name:       req.Name,
			CategoryID: req.CategoryId,
			Price:      req.Price,
		}

		if err := repos.InventoryRepo.CreateProduct(ctx, &product); err != nil {
			return err
		}

		if err := repos.InventoryRepo.InsertStock(ctx, &models.Inventory{
			ProductID: product.ID,
			Stock:     req.Stock,
		}); err != nil {
			return err
		}
		return nil
	})
}

func (s *InventoryService) ListProducts(
	ctx context.Context,
	f dto.ProductFilter,
) ([]models.ProductWithSC, string, error) {

	products, cursor, err := s.Repository.InventoryRepo.GetProducts(ctx, f)
	if err != nil {
		return nil, "", err
	}

	var nextCursor string
	if cursor != nil {
		nextCursor = Cursor.EncodeCursor(*cursor)
	}

	return products, nextCursor, nil
}

func (s *InventoryService) ProductById(ctx context.Context, product_id string) (*models.ProductWithSC, error) {
	return s.Repository.InventoryRepo.GetProduct(ctx, product_id)
}

func (s *InventoryService) UpdateStock(ctx context.Context, req *dto.UpdateStock) (int, error) {

	inventory, err := s.Repository.InventoryRepo.GetStock(ctx, req.ProductId)
	if err != nil {
		return 0, err
	}
	if req.Operation == dto.Add {
		stock := models.Inventory{
			ProductID: req.ProductId,
			Stock:     req.Stock + inventory.Stock,
		}
		err := s.Repository.InventoryRepo.UpdateStock(ctx, &stock)
		if err != nil {
			return 0, err
		}

		return stock.Stock, nil
	}

	if req.Operation == dto.Substract {
		if inventory.Stock < req.Stock {
			return 0, errors.New("Not enough Stock!!")
		}
		stock := models.Inventory{
			ProductID: req.ProductId,
			Stock:     inventory.Stock - req.Stock,
		}
		err := s.Repository.InventoryRepo.UpdateStock(ctx, &stock)
		if err != nil {
			return 0, err
		}
		return stock.Stock, nil
	}

	return 0, errors.New("Enter a valid Operation")
}

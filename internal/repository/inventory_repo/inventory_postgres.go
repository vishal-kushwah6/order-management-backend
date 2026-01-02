package inventoryrepo

import (
	"context"
	"fmt"
	database "orderManagement/internal/Database"
	"orderManagement/internal/dto"
	"orderManagement/internal/models"
	cursor "orderManagement/pkg"

	"github.com/lib/pq"
)

type InventoryRepo struct {
	DB database.DBTX
}

func NewInventoryRepo(DB database.DBTX) InventoryRepository {
	return &InventoryRepo{
		DB: DB,
	}
}

// catogory
func (i *InventoryRepo) CreateCategory(ctx context.Context, category string) error {
	query := `INSERT INTO categories(name)
	          VALUES($1)`
	_, err := i.DB.ExecContext(ctx, query, category)
	return err
}

func (i *InventoryRepo) GetAllCategories(ctx context.Context) ([]*models.Category, error) {
	query := `SELECT id,name 
	 			FROM categories`
	var categories []*models.Category
	err := i.DB.SelectContext(ctx, &categories, query)
	return categories, err
}

func (i *InventoryRepo) CreateProduct(ctx context.Context, p *models.Product) error {

	query := `
		INSERT INTO products (name, category_id, price)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	return i.DB.
		QueryRowxContext(ctx, query, p.Name, p.CategoryID, p.Price).
		Scan(&p.ID, &p.CreatedAt)

}

func (i *InventoryRepo) GetProduct(ctx context.Context, product_id string) (*models.ProductWithSC, error) {
	query := `SELECT 
		p.id,
		p.name,
		c.name AS category_name,
		p.price,
		i.stock,
		p.created_at
	FROM products p
	JOIN categories c ON p.category_id = c.id
	JOIN inventory i ON p.id = i.product_id
	WHERE p.id=$1`

	var product models.ProductWithSC

	err := i.DB.GetContext(ctx, &product, query, product_id)

	return &product, err
}

func (i *InventoryRepo) UpdateStock(ctx context.Context, stock *models.Inventory) error {
	query := `UPDATE inventory 
	SET stock = $1
	WHERE product_id = $2`

	_, err := i.DB.ExecContext(ctx, query, stock.Stock, stock.ProductID)
	return err
}

func (i *InventoryRepo) GetStock(ctx context.Context, product_id string) (*models.Inventory, error) {
	query := `SELECT product_id,stock
			FROM inventory 
			WHERE product_id = $1`
	var inventory models.Inventory
	err := i.DB.GetContext(ctx, &inventory, query, product_id)
	return &inventory, err
}

func (i *InventoryRepo) InsertStock(ctx context.Context, inventory *models.Inventory) error {
	query := `
		INSERT INTO inventory (product_id, stock)
		VALUES ($1, $2)
	`

	_, err := i.DB.ExecContext(ctx, query, inventory.ProductID, inventory.Stock)
	return err

}

func (i *InventoryRepo) GetProducts(
	ctx context.Context,
	f dto.ProductFilter,
) ([]models.ProductWithSC, *cursor.ProductCursor, error) {

	query := `
	SELECT 
		p.id,
		p.name,
		c.name AS category_name,
		p.price,
		i.stock,
		p.created_at
	FROM products p
	JOIN categories c ON p.category_id = c.id
	JOIN inventory i ON p.id = i.product_id
	WHERE 1=1
	`

	args := []any{}
	argPos := 1

	// Category filter
	if len(f.CategoryIDs) > 0 {
		query += fmt.Sprintf(" AND p.category_id = ANY($%d)", argPos)
		args = append(args, pq.Array(f.CategoryIDs))
		argPos++
	}

	// Price filters
	if f.MinPrice != nil {
		query += fmt.Sprintf(" AND p.price >= $%d", argPos)
		args = append(args, *f.MinPrice)
		argPos++
	}

	if f.MaxPrice != nil {
		query += fmt.Sprintf(" AND p.price <= $%d", argPos)
		args = append(args, *f.MaxPrice)
		argPos++
	}

	// Cursor pagination (stable)
	if f.Cursor != nil {
		query += fmt.Sprintf(
			" AND (p.created_at, p.id) < ($%d, $%d)",
			argPos,
			argPos+1,
		)
		args = append(args, f.Cursor.CreatedAt, f.Cursor.ID)
		argPos += 2
	}

	// Sorting
	switch f.Sort {
	case "price_asc":
		query += " ORDER BY p.price ASC, p.id ASC"
	case "price_desc":
		query += " ORDER BY p.price DESC, p.id DESC"
	default:
		query += " ORDER BY p.created_at DESC, p.id DESC"
	}

	limit := f.Limit
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	fmt.Println("limit from request:", f.Limit)

	query += fmt.Sprintf(" LIMIT $%d", argPos)
	args = append(args, limit+1)

	var products []models.ProductWithSC
	if err := i.DB.SelectContext(ctx, &products, query, args...); err != nil {
		return nil, nil, err
	}

	// Next cursor
	var nextCursor *cursor.ProductCursor

	if len(products) > limit {
		last := products[limit-1]

		nextCursor = &cursor.ProductCursor{
			CreatedAt: last.CreatedAt,
			ID:        last.ID,
		}

		products = products[:limit]
	}

	return products, nextCursor, nil

}

func (i *InventoryRepo) GetProductsByIds(
	ctx context.Context,
	productIds []string,
) (map[string]dto.ProductWithPS, error) {

	if len(productIds) == 0 {
		return map[string]dto.ProductWithPS{}, nil
	}

	query := `
		SELECT 
			p.id AS product_id,
			p.price,
			i.stock
		FROM products p
		JOIN inventory i ON i.product_id = p.id
		WHERE p.id = ANY($1)
	`

	var products []dto.ProductWithPS
	if err := i.DB.SelectContext(ctx, &products, query, pq.Array(productIds)); err != nil {
		return nil, err
	}

	result := make(map[string]dto.ProductWithPS, len(products))
	for _, p := range products {
		result[p.ProductId] = p
	}

	return result, nil
}

package repository

import (
	database "orderManagement/internal/Database"
	inventoryrepo "orderManagement/internal/repository/inventory_repo"
	orderrepository "orderManagement/internal/repository/order_repository"
	userrepo "orderManagement/internal/repository/user_repository"
)

type RepositoryManger struct {
	UserRepo      userrepo.UserRepository
	InventoryRepo inventoryrepo.InventoryRepository
	OrderRepo     orderrepository.OrderRepository
}

func NewRepository(DB database.DBTX) RepositoryManger {
	return RepositoryManger{
		UserRepo:      userrepo.NewUserRepo(DB),
		InventoryRepo: inventoryrepo.NewInventoryRepo(DB),
		OrderRepo:     orderrepository.NewOrderRepo(DB),
	}
}

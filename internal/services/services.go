package services

import (
	database "orderManagement/internal/Database"
	"orderManagement/internal/repository"
	inventoryservice "orderManagement/internal/services/inventory_service"
	orderservice "orderManagement/internal/services/order_service"
	userservice "orderManagement/internal/services/user_service"
)

type ServiceManager struct {
	UserService      userservice.UserService
	InventoryService inventoryservice.InventoryService
	Orderservice     orderservice.OrderService
}

func NewServiceManager(repo repository.RepositoryManger, pg *database.Postgres, secret string) ServiceManager {
	return ServiceManager{
		UserService:      *userservice.NewUserService(repo, secret, pg),
		InventoryService: *inventoryservice.NewInventoryService(repo, pg),
		Orderservice:     orderservice.NewOrderService(repo, *pg),
	}
}

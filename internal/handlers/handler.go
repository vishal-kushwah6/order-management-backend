package handlers

import (
	inventorthandler "orderManagement/internal/handlers/inventort_handler"
	orderhandler "orderManagement/internal/handlers/order_handler"
	userhanlder "orderManagement/internal/handlers/user_hanlder"
	"orderManagement/internal/services"
)

type HandlerManager struct {
	UserHandler      userhanlder.UserHandler
	InventoryHandler inventorthandler.InventoryHandler
	OrderHandler     orderhandler.OrderHandler
}

func NewHandler(services services.ServiceManager) HandlerManager {
	return HandlerManager{
		UserHandler:      *userhanlder.NewUserHanlder(services),
		InventoryHandler: *inventorthandler.NewInventoryHandler(services),
		OrderHandler:     orderhandler.NewOrderHandler(services),
	}
}

package orderhandler

import (
	"net/http"
	"orderManagement/internal/dto"
	userhanlder "orderManagement/internal/handlers/user_hanlder"
	"orderManagement/internal/services"
	"orderManagement/pkg/validator"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	Services services.ServiceManager
}

func NewOrderHandler(services services.ServiceManager) OrderHandler {
	return OrderHandler{
		Services: services,
	}
}

func (h *OrderHandler) PlaceOrder(ctx *gin.Context) {
	userdetail := userhanlder.UserDetails(ctx.Keys)
	var req dto.PlaceOrderRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	if err := validator.ValidateStruct(req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   "validation error",
			Data:    validator.FormatValidationError(err),
		})
		return
	}

	TotalAmount, err := h.Services.Orderservice.PlaceOrder(ctx.Request.Context(), userdetail.UserId, req)

	if err != nil {
		ctx.JSON(500, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	ctx.JSON(200, dto.Response{
		Success: true,
		Message: "Order Placed Successfull!!",
		Data: map[string]any{
			"total_amount": TotalAmount,
			"order":        req,
		},
	})

}

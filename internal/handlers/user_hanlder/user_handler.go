package userhanlder

import (
	"net/http"
	"orderManagement/internal/dto"
	"orderManagement/internal/models"
	"orderManagement/internal/services"
	"orderManagement/pkg/validator"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	Services services.ServiceManager
}

func NewUserHanlder(Services services.ServiceManager) *UserHandler {
	return &UserHandler{
		Services: Services,
	}
}

func (h *UserHandler) Login(ctx *gin.Context) {

	var req *dto.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	err := validator.ValidateStruct(req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   validator.FormatValidationError(err),
		})
		return
	}

	token, err := h.Services.UserService.Login(ctx.Request.Context(), req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusAccepted, dto.Response{
		Success: true,
		Message: "Login Successful!!",
		Data: map[string]any{
			"token": token,
		},
	})
}

func (h *UserHandler) Register(ctx *gin.Context) {
	var req *dto.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	if err := validator.ValidateStruct(req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   validator.FormatValidationError(err),
		})
		return
	}
	res, err := h.Services.UserService.RegisterUser(ctx.Request.Context(), req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusCreated, dto.Response{
		Success: true,
		Message: "User registor succesfully",
		Data:    res,
	})
}

func (h *UserHandler) AddUserAddr(ctx *gin.Context) {
	userDetials := UserDetails(ctx.Keys)

	var req *dto.AddAddressReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   "Adding Address failed " + err.Error(),
		})
		return
	}

	err := h.Services.UserService.AddAddress(ctx.Request.Context(), userDetials.UserId, req.City)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusAccepted, dto.Response{
		Success: true,
		Message: "Address registered successfully!!",
		Data:    req,
	})
}

func (h *UserHandler) UpdateRole(ctx *gin.Context) {
	userDetials := UserDetails(ctx.Keys)

	if !userDetials.Role.IsAdmin() {
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Success: false,
			Error:   "You are not authorized to change user role",
		})
		return
	}

	var req *dto.UpdateRole

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	if !req.Role.IsValid() {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   "Enter a valid role",
		})
		return
	}

	err := h.Services.UserService.UpdateRole(ctx.Request.Context(), *req)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusAccepted, dto.Response{
		Success: true,
		Message: "Role Updated successfully!!",
		Data:    req,
	})
}

func UserDetails(keys map[any]any) *dto.UserDetial {

	user_id := keys["user_id"].(string)
	role := keys["role"].(models.Role)

	return &dto.UserDetial{
		UserId: user_id,
		Role:   role,
	}
}

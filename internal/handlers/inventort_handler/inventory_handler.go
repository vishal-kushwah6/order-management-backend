package inventorthandler

import (
	"net/http"
	"orderManagement/internal/dto"
	userhanlder "orderManagement/internal/handlers/user_hanlder"
	"orderManagement/internal/services"
	Cursor "orderManagement/pkg"
	"orderManagement/pkg/validator"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type InventoryHandler struct {
	Services services.ServiceManager
}

func NewInventoryHandler(Services services.ServiceManager) *InventoryHandler {
	return &InventoryHandler{
		Services: Services,
	}
}

func (h *InventoryHandler) CreateCategory(ctx *gin.Context) {
	var category *dto.CategoryReq
	if err := ctx.ShouldBindJSON(&category); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	userDetail := userhanlder.UserDetails(ctx.Keys)

	if !userDetail.Role.IsAdmin() {
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Success: false,
			Error:   "You are not authorized to create category",
		})
		return
	}

	err := h.Services.InventoryService.CreateCategory(ctx.Request.Context(), category.Name)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusAccepted, dto.Response{
		Success: true,
		Message: "Category created successfully!!",
		Data:    category,
	})
}

func (h *InventoryHandler) GetAllCategory(ctx *gin.Context) {
	categories, err := h.Services.InventoryService.GetAllCategories(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusAccepted, dto.Response{
		Success: true,
		Message: "Category created successfully!!",
		Data:    categories,
	})
}

func (h *InventoryHandler) CreateProduct(ctx *gin.Context) {
	userdetails := userhanlder.UserDetails(ctx.Keys)

	if !userdetails.Role.IsAdmin() {
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Success: false,
			Error:   "You are not authorized to Create Product",
		})
		return
	}

	var req *dto.CreateProductReq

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
			Error:   "Validation error",
			Data:    validator.FormatValidationError(err),
		})
		return
	}

	err := h.Services.InventoryService.CreateProduct(ctx.Request.Context(), req)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusAccepted, dto.Response{
		Success: true,
		Message: "Product created successfully!!",
		Data:    req,
	})
}

func (h *InventoryHandler) ProductList(ctx *gin.Context) {

	Limit, err := strconv.Atoi(ctx.Query("limit"))
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}
	filter := dto.ProductFilter{
		Limit: Limit,
		Sort:  ctx.Query("sort"),
	}

	if cat := ctx.Query("categories"); cat != "" {
		filter.CategoryIDs = strings.Split(cat, ",")
	}

	if min := ctx.Query("min_price"); min != "" {
		v, _ := strconv.ParseFloat(min, 64)
		filter.MinPrice = &v
	}

	if max := ctx.Query("max_price"); max != "" {
		v, _ := strconv.ParseFloat(max, 64)
		filter.MaxPrice = &v
	}

	if cursor := ctx.Query("cursor"); cursor != "" {
		filter.Cursor, _ = Cursor.DecodeCursor(cursor)
	}

	products, nextCursor, err := h.Services.InventoryService.ListProducts(ctx.Request.Context(), filter)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, dto.PaginatedResponse{
		Success:    true,
		NextCursur: nextCursor,
		Data:       products,
	})
}

func (h *InventoryHandler) Product(ctx *gin.Context) {
	product_id := ctx.Param("product_id")

	product, err := h.Services.InventoryService.ProductById(ctx, product_id)

	if err != nil {
		ctx.JSON(500, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	ctx.JSON(200, dto.Response{
		Success: true,
		Data:    product,
	})
}

func (h *InventoryHandler) UpdateStock(ctx *gin.Context) {

	userdetail := userhanlder.UserDetails(ctx.Keys)

	if !userdetail.Role.IsAdmin() {
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Success: false,
			Error:   "You are not authorized to Update Stock",
		})
		return
	}
	var req dto.UpdateStock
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
			Error:   "Validation error",
			Data:    validator.FormatValidationError(err),
		})
		return
	}

	updatedStock, err := h.Services.InventoryService.UpdateStock(ctx.Request.Context(), &req)

	if err != nil {
		ctx.JSON(500, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	ctx.JSON(200, dto.Response{
		Success: true,
		Message: "stock updated successfully!!",
		Data: dto.UpdateStock{
			ProductId: req.ProductId,
			Stock:     updatedStock,
		},
	})
}

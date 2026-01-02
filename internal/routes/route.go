package routes

import (
	"orderManagement/configs"
	database "orderManagement/internal/Database"
	"orderManagement/internal/handlers"
	"orderManagement/internal/logger"
	"orderManagement/internal/middleware"
	"orderManagement/internal/repository"
	"orderManagement/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func RegisterRoutes(r *gin.Engine, cfg *configs.Config, db *sqlx.DB, logger logger.Logger) {
	api := r.Group("/api")

	v1 := api.Group("/v1")

	v1.Use(middleware.Logger(logger))

	repo := repository.NewRepository(db)
	service := services.NewServiceManager(repo, database.NewPostgres(db), cfg.Auth.JwtSecret)
	handler := handlers.NewHandler(service)
	{
		v1.POST("/register", handler.UserHandler.Register)
		v1.GET("/login", handler.UserHandler.Login)
	}

	v1.Use(middleware.AuthMiddleware(cfg.Auth.JwtSecret))

	{
		v1.POST("/add/address", handler.UserHandler.AddUserAddr)
		v1.POST("add/category", handler.InventoryHandler.CreateCategory)
		v1.POST("add/product", handler.InventoryHandler.CreateProduct)
		v1.POST("/update/role", handler.UserHandler.UpdateRole)

		v1.GET("/categories", handler.InventoryHandler.GetAllCategory)
		v1.GET("/products", handler.InventoryHandler.ProductList)
		v1.GET("/products/:product_id", handler.InventoryHandler.Product)

		v1.POST("/product/stock/update", handler.InventoryHandler.UpdateStock)

		v1.POST("order", handler.OrderHandler.PlaceOrder)

	}

}

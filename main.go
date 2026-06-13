// Shop Manager is a lightweight backend system for individual sellers and small studios.
// It provides product management, inventory auditing, order processing, and business statistics.
package main

import (
	"fmt"
	"log"
	"os"

	"shop-manager/config"
	"shop-manager/database"
	"shop-manager/internal/handler"
	"shop-manager/internal/middleware"
	"shop-manager/internal/repository"
	"shop-manager/internal/service"
	"shop-manager/pkg/logger"

	_ "shop-manager/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Shop Manager API
// @version 1.0
// @description A lightweight backend system for individual sellers and small studios

// @host localhost:8080
// @BasePath /api

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	zlog := logger.Init(cfg.Log.Level, cfg.Log.Format)
	zlog.Info().Msg("starting shop-manager")

	db, err := database.Connect(cfg.Database.DSN)
	if err != nil {
		zlog.Fatal().Err(err).Msg("failed to connect database")
	}

	if err := database.RunMigrations(db); err != nil {
		zlog.Fatal().Err(err).Msg("failed to run migrations")
	}

	// Repository layer
	productRepo := repository.NewProductRepository(db)
	logRepo := repository.NewInventoryLogRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	statsRepo := repository.NewStatsRepository(db)

	// Service layer
	productSvc := service.NewProductService(productRepo)
	inventorySvc := service.NewInventoryService(db, productRepo, logRepo)
	orderSvc := service.NewOrderService(db, orderRepo, productRepo, logRepo)
	statsSvc := service.NewStatsService(statsRepo)

	// Handler layer
	productHandler := handler.NewProductHandler(productSvc)
	inventoryHandler := handler.NewInventoryHandler(inventorySvc)
	orderHandler := handler.NewOrderHandler(orderSvc)
	statsHandler := handler.NewStatsHandler(statsSvc)

	gin.SetMode(cfg.Server.Mode)
	r := gin.New()
	r.Use(middleware.Recovery(zlog))
	r.Use(middleware.Logger(zlog))

	// Swagger documentation — accessible at http://localhost:8080/swagger/index.html
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Route registration
	api := r.Group("/api")
	{
		product := api.Group("/products")
		{
			product.POST("", productHandler.CreateProduct)
			product.GET("", productHandler.ListProducts)
			product.GET("/:id", productHandler.GetProduct)
			product.PUT("/:id", productHandler.UpdateProduct)
			product.PUT("/:id/status", productHandler.UpdateProductStatus)
			product.POST("/:id/stock-in", inventoryHandler.StockIn)
			product.POST("/:id/stock-out", inventoryHandler.StockOut)
			product.GET("/:id/logs", inventoryHandler.GetProductLogs)
		}

		orders := api.Group("/orders")
		{
			orders.POST("", orderHandler.CreateOrder)
			orders.GET("", orderHandler.ListOrders)
			orders.GET("/:id", orderHandler.GetOrder)
			orders.PUT("/:id/status", orderHandler.UpdateOrderStatus)
		}

		stats := api.Group("/stats")
		{
			stats.GET("/revenue", statsHandler.GetRevenue)
			stats.GET("/top-products", statsHandler.GetTopProducts)
			stats.GET("/inventory-alert", statsHandler.GetLowStockProducts)
		}
	}

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	zlog.Info().Str("addr", addr).Msg("server starting")

	if err := r.Run(addr); err != nil {
		fmt.Fprintf(os.Stderr, "server failed: %v\n", err)
		os.Exit(1)
	}
}

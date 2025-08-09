package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ecommerce/shared/utils"
	"github.com/ecommerce/stock-service/config"
	"github.com/ecommerce/stock-service/handlers"
	"github.com/ecommerce/stock-service/kafka"
	"github.com/ecommerce/stock-service/middleware"
	"github.com/ecommerce/stock-service/repository"
	"github.com/ecommerce/stock-service/services"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	if err := godotenv.Load("../../.env"); err != nil {
		log.Printf("Warning: .env file not found")
	}

	cfg := config.LoadConfig()

	db, err := initDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	jwtManager := utils.NewJWTManager(cfg.JWTSecret, 7*24*time.Hour)

	// Initialize repositories and services
	inventoryRepo := repository.NewInventoryRepository(db)
	stockService := services.NewStockService(inventoryRepo)
	stockHandler := handlers.NewStockHandler(stockService)

	// Initialize Kafka consumer
	kafkaConsumer, err := kafka.NewConsumer(cfg, stockService)
	if err != nil {
		log.Printf("Warning: Failed to initialize Kafka consumer: %v", err)
	} else {
		go kafkaConsumer.Start()
		defer kafkaConsumer.Stop()
	}

	// Initialize Kafka producer
	kafkaProducer, err := kafka.NewProducer(cfg)
	if err != nil {
		log.Printf("Warning: Failed to initialize Kafka producer: %v", err)
	} else {
		stockService.SetProducer(kafkaProducer)
		defer kafkaProducer.Close()
	}

	router := setupRouter(stockHandler, jwtManager)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: router,
	}

	go func() {
		log.Printf("Stock Service starting on port %d", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func initDatabase(cfg *config.Config) (*sql.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=stock_db sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword)
	
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}

func setupRouter(stockHandler *handlers.StockHandler, jwtManager *utils.JWTManager) *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"service":   "stock-service",
			"timestamp": time.Now(),
		})
	})

	api := router.Group("/api/v1")
	{
		// Public endpoints
		stock := api.Group("/stock")
		{
			stock.GET("/:productId", stockHandler.GetStock)
			stock.GET("/batch", stockHandler.GetBatchStock)
		}
		
		// Protected endpoints
		protected := api.Group("/stock")
		protected.Use(middleware.AuthMiddleware(jwtManager))
		protected.Use(middleware.RequireRole("ADMIN", "SUPER_ADMIN", "SELLER"))
		{
			protected.POST("/reserve", stockHandler.ReserveStock)
			protected.POST("/release", stockHandler.ReleaseStock)
			protected.POST("/adjust", stockHandler.AdjustStock)
			protected.POST("/restock", stockHandler.Restock)
			protected.GET("/movements/:productId", stockHandler.GetStockMovements)
			protected.GET("/low-stock", stockHandler.GetLowStockProducts)
			protected.PUT("/reorder-levels", stockHandler.UpdateReorderLevels)
		}
	}

	return router
}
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

	"github.com/ecommerce/products-service/config"
	"github.com/ecommerce/products-service/handlers"
	"github.com/ecommerce/products-service/middleware"
	"github.com/ecommerce/products-service/repository"
	"github.com/ecommerce/products-service/services"
	"github.com/ecommerce/shared/utils"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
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

	redisClient := initRedis(cfg)
	defer redisClient.Close()

	jwtManager := utils.NewJWTManager(cfg.JWTSecret, 7*24*time.Hour)

	productRepo := repository.NewProductRepository(db)
	cacheService := services.NewCacheService(redisClient)
	productService := services.NewProductService(productRepo, cacheService)
	productHandler := handlers.NewProductHandler(productService)

	router := setupRouter(productHandler, jwtManager)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: router,
	}

	go func() {
		log.Printf("Products Service starting on port %d", cfg.Port)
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
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=products_db sslmode=disable",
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

func initRedis(cfg *config.Config) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       0,
	})
}

func setupRouter(productHandler *handlers.ProductHandler, jwtManager *utils.JWTManager) *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"service":   "products-service",
			"timestamp": time.Now(),
		})
	})

	api := router.Group("/api/v1")
	{
		// Public endpoints
		products := api.Group("/products")
		{
			products.GET("", productHandler.ListProducts)
			products.GET("/:id", productHandler.GetProduct)
			products.GET("/search", productHandler.SearchProducts)
			products.GET("/categories", productHandler.GetCategories)
			products.GET("/brands", productHandler.GetBrands)
		}
		
		// Protected endpoints (admin/seller only)
		protected := api.Group("/products")
		protected.Use(middleware.AuthMiddleware(jwtManager))
		protected.Use(middleware.RequireRole("ADMIN", "SUPER_ADMIN", "SELLER"))
		{
			protected.POST("", productHandler.CreateProduct)
			protected.PUT("/:id", productHandler.UpdateProduct)
			protected.DELETE("/:id", productHandler.DeleteProduct)
			protected.POST("/:id/images", productHandler.AddProductImage)
			protected.DELETE("/:id/images/:imageId", productHandler.DeleteProductImage)
			protected.PUT("/:id/stock", productHandler.UpdateStock)
		}
	}

	return router
}
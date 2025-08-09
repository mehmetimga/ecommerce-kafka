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

	"github.com/ecommerce/users-service/config"
	"github.com/ecommerce/users-service/handlers"
	"github.com/ecommerce/users-service/middleware"
	"github.com/ecommerce/users-service/repository"
	"github.com/ecommerce/users-service/services"
	"github.com/ecommerce/shared/utils"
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

	userRepo := repository.NewUserRepository(db)
	userService := services.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	router := setupRouter(userHandler, jwtManager)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: router,
	}

	go func() {
		log.Printf("Users Service starting on port %d", cfg.Port)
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
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=users_db sslmode=disable",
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

func setupRouter(userHandler *handlers.UserHandler, jwtManager *utils.JWTManager) *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"service":   "users-service",
			"timestamp": time.Now(),
		})
	})

	api := router.Group("/api/v1")
	{
		// Public endpoints
		api.GET("/users/:id", userHandler.GetUser)
		
		// Protected endpoints
		protected := api.Group("/users")
		protected.Use(middleware.AuthMiddleware(jwtManager))
		{
			protected.GET("", userHandler.ListUsers)
			protected.POST("", middleware.RequireRole("ADMIN", "SUPER_ADMIN"), userHandler.CreateUser)
			protected.PUT("/:id", userHandler.UpdateUser)
			protected.DELETE("/:id", middleware.RequireRole("ADMIN", "SUPER_ADMIN"), userHandler.DeleteUser)
			protected.GET("/profile", userHandler.GetProfile)
			protected.PUT("/profile", userHandler.UpdateProfile)
			protected.PUT("/password", userHandler.ChangePassword)
		}
	}

	return router
}
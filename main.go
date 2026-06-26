package main

import (
	"log"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"

	"go-backend/internal/database"
	"go-backend/internal/handler"
	"go-backend/internal/repository/postgres"
)

func main() {
	dbCfg := database.Config{
		Host:     envOrDefault("DB_HOST", "localhost"),
		Port:     envIntOrDefault("DB_PORT", 5432),
		User:     envOrDefault("DB_USER", "postgres"),
		Password: envOrDefault("DB_PASSWORD", "postgres"),
		DBName:   envOrDefault("DB_NAME", "ecommerce"),
		SSLMode:  envOrDefault("DB_SSLMODE", "disable"),
	}

	db, err := database.Connect(dbCfg)
	if err != nil {
		log.Fatalf("database connection: %v", err)
	}
	defer db.Close()

	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("database migration: %v", err)
	}

	productRepo := postgres.NewProductRepository(db)
	productHandler := handler.NewProductHandler(productRepo)

	r := gin.Default()

	api := r.Group("/api/products")
	{
		api.POST("", productHandler.Create)
		api.GET("", productHandler.List)
		api.GET("/:id", productHandler.GetByID)
		api.PUT("/:id", productHandler.Update)
		api.DELETE("/:id", productHandler.Delete)
	}

	port := envOrDefault("PORT", "8080")
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func envIntOrDefault(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return defaultVal
}

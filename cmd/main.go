package main

// Tujuan: Inisialisasi aplikasi dan mulai server
import (
	"fmt"
	"log"

	"go-api/internal/application/auth"
	"go-api/internal/application/order"
	"go-api/internal/application/product"
	"go-api/internal/config"
	httpDelivery "go-api/internal/delivery/http"
	"go-api/internal/delivery/http/handler"
	"go-api/internal/delivery/http/middleware"
	"go-api/internal/infrastructure/cache"
	"go-api/internal/infrastructure/database"
	"go-api/internal/infrastructure/repository/postgres"
	"go-api/internal/infrastructure/repository/redis"
	"go-api/internal/infrastructure/security"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	log.Println("✅ Configuration loaded")

	// Connect to PostgreSQL
	db, err := database.NewPostgresDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	log.Println("✅ Database connected")

	// Connect to Redis
	redisClient, err := cache.NewRedisClient(&cfg.Redis)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	log.Println("✅ Redis connected")

	// Initialize JWT service
	jwtService := security.NewJWTService(&cfg.JWT)
	log.Println("✅ JWT service initialized")

	// Initialize repositories
	userRepo := postgres.NewUserRepository(db)
	tokenRepo := redis.NewTokenRepository(redisClient)
	productRepo := postgres.NewProductRepository(db)
	orderRepo := postgres.NewOrderRepository(db)
	log.Println("✅ Repositories initialized")

	// Initialize use cases
	authUseCase := auth.NewAuthUseCase(userRepo, tokenRepo, jwtService)
	productUseCase := product.NewProductUseCase(productRepo)
	orderUseCase := order.NewOrderUseCase(orderRepo, productRepo, userRepo)
	exportService := order.NewExportService()
	log.Println("✅ Use cases initialized")

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authUseCase)
	productHandler := handler.NewProductHandler(productUseCase)
	orderHandler := handler.NewOrderHandler(orderUseCase, exportService)
	log.Println("✅ Handlers initialized")

	// Initialize middlewares
	authMiddleware := middleware.NewAuthMiddleware(authUseCase)
	log.Println("✅ Middlewares initialized")

	// Setup router
	router := httpDelivery.NewRouter(authHandler, productHandler, orderHandler, authMiddleware)
	engine := router.Setup()
	log.Println("✅ Router configured")

	// Start server
	address := fmt.Sprintf(":%s", cfg.App.Port)
	log.Printf("🚀 Server starting on http://localhost%s", address)
	log.Printf("📋 Environment: %s", cfg.App.Env)
	log.Println("================================")

	if err := engine.Run(address); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

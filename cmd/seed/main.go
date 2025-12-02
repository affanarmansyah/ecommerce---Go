package main

import (
	"log"

	"go-api/internal/config"
	"go-api/internal/domain/order"
	"go-api/internal/domain/product"
	"go-api/internal/domain/user"
	"go-api/internal/infrastructure/database"
	"go-api/internal/infrastructure/security"
)

func main() {
	log.Println("================================")
	log.Println("SEEDING DATABASE")
	log.Println("================================")

	// Load config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	db, err := database.NewPostgresDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate tables (CORRECT ORDER!)
	log.Println("Running migrations...")

	// 1. Migrate roles first (no FK)
	if err := db.AutoMigrate(&user.Role{}); err != nil {
		log.Fatalf("Failed to migrate roles: %v", err)
	}
	log.Println("✅ Roles table migrated")

	// 2. Migrate users (has FK to roles)
	if err := db.AutoMigrate(&user.User{}); err != nil {
		log.Fatalf("Failed to migrate users: %v", err)
	}
	log.Println("✅ Users table migrated")

	// 3. Migrate products (no FK)
	if err := db.AutoMigrate(&product.Product{}); err != nil {
		log.Fatalf("Failed to migrate products: %v", err)
	}
	log.Println("✅ Products table migrated")

	// 4. Migrate orders (has FK to users)
	if err := db.AutoMigrate(&order.Order{}); err != nil {
		log.Fatalf("Failed to migrate orders: %v", err)
	}
	log.Println("✅ Orders table migrated")

	// 5. Migrate order_items (has FK to orders and products)
	if err := db.AutoMigrate(&order.OrderItem{}); err != nil {
		log.Fatalf("Failed to migrate order_items: %v", err)
	}
	log.Println("✅ Order items table migrated")

	log.Println("✅ All migrations completed")

	// Seed roles
	log.Println("\nSeeding roles...")
	roles := []user.Role{
		{RoleID: user.RoleAdmin, Name: user.RoleNameAdmin},
		{RoleID: user.RoleCustomer, Name: user.RoleNameCustomer},
	}

	for _, role := range roles {
		if err := db.FirstOrCreate(&role, user.Role{RoleID: role.RoleID}).Error; err != nil {
			log.Printf("❌ Failed to seed role %s: %v", role.Name, err)
		} else {
			log.Printf("✅ Role: %s (ID: %d)", role.Name, role.RoleID)
		}
	}

	// Seed test users
	log.Println("\nSeeding test users...")

	// Admin user
	adminPassword, _ := security.HashPassword("admin123")
	admin := user.User{
		Email:    "admin@example.com",
		Password: adminPassword,
		RoleID:   user.RoleAdmin,
	}
	if err := db.FirstOrCreate(&admin, user.User{Email: admin.Email}).Error; err != nil {
		log.Printf("❌ Failed to seed admin: %v", err)
	} else {
		log.Printf("✅ Admin: %s (password: admin123)", admin.Email)
	}

	// Customer user
	customerPassword, _ := security.HashPassword("customer123")
	customer := user.User{
		Email:    "customer@example.com",
		Password: customerPassword,
		RoleID:   user.RoleCustomer,
	}
	if err := db.FirstOrCreate(&customer, user.User{Email: customer.Email}).Error; err != nil {
		log.Printf("❌ Failed to seed customer: %v", err)
	} else {
		log.Printf("✅ Customer: %s (password: customer123)", customer.Email)
	}

	// Seed sample products
	log.Println("\nSeeding sample products...")
	products := []product.Product{
		{ProductCode: "PROD-001", Name: "Laptop Dell XPS 13", Stock: 50},
		{ProductCode: "PROD-002", Name: "iPhone 15 Pro", Stock: 100},
		{ProductCode: "PROD-003", Name: "Samsung Galaxy S24", Stock: 75},
		{ProductCode: "PROD-004", Name: "MacBook Pro M3", Stock: 30},
		{ProductCode: "PROD-005", Name: "Sony WH-1000XM5", Stock: 200},
	}

	for _, p := range products {
		if err := db.FirstOrCreate(&p, product.Product{ProductCode: p.ProductCode}).Error; err != nil {
			log.Printf("❌ Failed to seed product %s: %v", p.ProductCode, err)
		} else {
			log.Printf("✅ Product: %s - %s (Stock: %d)", p.ProductCode, p.Name, p.Stock)
		}
	}

	log.Println("\n================================")
	log.Println("🎉 SEEDING COMPLETED!")
	log.Println("================================")
	log.Println("\n📋 Test Accounts:")
	log.Println("   Admin    : admin@example.com / admin123")
	log.Println("   Customer : customer@example.com / customer123")
	log.Println("\n📦 Sample Products: 5 products created")
	log.Println("================================")
}

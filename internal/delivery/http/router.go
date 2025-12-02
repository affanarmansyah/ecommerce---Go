package http

// Tujuan: Mapping URL → Handler
import (
	"go-api/internal/delivery/http/handler"
	"go-api/internal/delivery/http/middleware"

	"github.com/gin-gonic/gin"
)

type Router struct {
	authHandler    *handler.AuthHandler
	productHandler *handler.ProductHandler
	orderHandler   *handler.OrderHandler
	authMiddleware *middleware.AuthMiddleware
}

func NewRouter(
	authHandler *handler.AuthHandler,
	productHandler *handler.ProductHandler,
	orderHandler *handler.OrderHandler,
	authMiddleware *middleware.AuthMiddleware,
) *Router {
	return &Router{
		authHandler:    authHandler,
		productHandler: productHandler,
		orderHandler:   orderHandler,
		authMiddleware: authMiddleware,
	}
}

func (r *Router) Setup() *gin.Engine {
	router := gin.Default()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "OK",
			"message": "Server is running",
		})
	})

	// API routes
	api := router.Group("/api")
	{
		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", r.authHandler.Register)
			auth.POST("/login", r.authHandler.Login)

			protected := auth.Group("")
			protected.Use(r.authMiddleware.Authenticate())
			{
				protected.POST("/logout", r.authHandler.Logout)
				protected.GET("/me", r.authHandler.Me)
			}
		}

		// Product routes
		products := api.Group("/products")
		products.Use(r.authMiddleware.Authenticate())
		{
			// all Users
			products.GET("", r.productHandler.GetAllProducts)
			products.GET("/:id", r.productHandler.GetProductByID)

			// Admin
			admin := products.Group("")
			admin.Use(middleware.RequireAdmin())

			admin.POST("", r.productHandler.CreateProduct)
			admin.PUT("/:id", r.productHandler.UpdateProduct)
			admin.DELETE("/:id", r.productHandler.DeleteProduct)
		}

		// Order routes
		orders := api.Group("/orders")
		orders.Use(r.authMiddleware.Authenticate())
		{
			orders.POST("", r.orderHandler.CreateOrder)
			orders.GET("", r.orderHandler.GetAllOrders)
			orders.GET("/export", r.orderHandler.ExportOrders)
			orders.GET("/:id", r.orderHandler.GetOrderByID)
		}
	}

	return router
}

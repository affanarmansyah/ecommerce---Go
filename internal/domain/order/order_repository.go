package order

import (
	"context"
	"time"
)

// FilterParams represents order filter parameters
type FilterParams struct {
	StartDate   *time.Time
	EndDate     *time.Time
	ProductCode string
	CustomerID  *int // For filtering by customer
	Keyword     string
	Page        int
	PageSize    int
}

// Repository defines order repository interface
type Repository interface {
	// Create creates a new order with items
	Create(ctx context.Context, order *Order) error

	// GetByID retrieves order by ID with items
	GetByID(ctx context.Context, orderID int) (*Order, error)

	// GetByIDWithDetails retrieves order with full details (items + products)
	GetByIDWithDetails(ctx context.Context, orderID int) (*Order, error)

	// GetAll retrieves all orders with filters
	GetAll(ctx context.Context, filter FilterParams) ([]Order, int64, error)

	// GetByCustomerID retrieves orders by customer ID
	GetByCustomerID(ctx context.Context, customerID int, filter FilterParams) ([]Order, int64, error)

	// ExistsByCode checks if order code already exists
	ExistsByCode(ctx context.Context, code string) (bool, error)

	// GetOrdersByProductCode gets orders containing specific product
	GetOrdersByProductCode(ctx context.Context, productCode string, filter FilterParams) ([]Order, int64, error)
}

package postgres

import (
	"context"
	"errors"
	"fmt"

	"go-api/internal/domain/order"

	"gorm.io/gorm"
)

type orderRepository struct {
	db *gorm.DB
}

// NewOrderRepository creates new order repository
func NewOrderRepository(db *gorm.DB) order.Repository {
	return &orderRepository{db: db}
}

// Create creates a new order with items
func (r *orderRepository) Create(ctx context.Context, o *order.Order) error {
	// Use transaction to ensure atomicity
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Create order
		if err := tx.Create(o).Error; err != nil {
			return fmt.Errorf("failed to create order: %w", err)
		}
		return nil
	})
}

// GetByID retrieves order by ID with items
func (r *orderRepository) GetByID(ctx context.Context, orderID int) (*order.Order, error) {
	var o order.Order
	if err := r.db.WithContext(ctx).
		Preload("OrderItems").
		First(&o, orderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, order.ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	return &o, nil
}

// GetByIDWithDetails retrieves order with full details
func (r *orderRepository) GetByIDWithDetails(ctx context.Context, orderID int) (*order.Order, error) {
	var o order.Order
	if err := r.db.WithContext(ctx).
		Preload("OrderItems").
		First(&o, orderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, order.ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	return &o, nil
}

// GetAll retrieves all orders with filters
func (r *orderRepository) GetAll(ctx context.Context, filter order.FilterParams) ([]order.Order, int64, error) {
	var orders []order.Order
	var total int64

	query := r.db.WithContext(ctx).Model(&order.Order{})

	// Apply filters
	query = r.applyFilters(query, filter)

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}

	// Apply pagination
	if filter.Page > 0 && filter.PageSize > 0 {
		offset := (filter.Page - 1) * filter.PageSize
		query = query.Offset(offset).Limit(filter.PageSize)
	}

	// Execute query with preload
	if err := query.Preload("OrderItems").Order("created_at DESC").Find(&orders).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get orders: %w", err)
	}

	return orders, total, nil
}

// GetByCustomerID retrieves orders by customer ID
func (r *orderRepository) GetByCustomerID(ctx context.Context, customerID int, filter order.FilterParams) ([]order.Order, int64, error) {
	filter.CustomerID = &customerID
	return r.GetAll(ctx, filter)
}

// ExistsByCode checks if order code already exists
func (r *orderRepository) ExistsByCode(ctx context.Context, code string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&order.Order{}).
		Where("order_code = ?", code).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check order code: %w", err)
	}
	return count > 0, nil
}

// GetOrdersByProductCode gets orders containing specific product
func (r *orderRepository) GetOrdersByProductCode(ctx context.Context, productCode string, filter order.FilterParams) ([]order.Order, int64, error) {
	var orders []order.Order
	var total int64

	query := r.db.WithContext(ctx).Model(&order.Order{}).
		Joins("JOIN order_items ON order_items.order_id = orders.order_id").
		Joins("JOIN products ON products.product_id = order_items.product_id").
		Where("products.product_code LIKE ?", "%"+productCode+"%")

	// Apply other filters
	query = r.applyFilters(query, filter)

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}

	// Apply pagination
	if filter.Page > 0 && filter.PageSize > 0 {
		offset := (filter.Page - 1) * filter.PageSize
		query = query.Offset(offset).Limit(filter.PageSize)
	}

	// Execute query
	if err := query.Preload("OrderItems").Order("orders.created_at DESC").Find(&orders).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get orders: %w", err)
	}

	return orders, total, nil
}

// applyFilters applies common filters to query
func (r *orderRepository) applyFilters(query *gorm.DB, filter order.FilterParams) *gorm.DB {
	if filter.StartDate != nil {
		query = query.Where("orders.created_at >= ?", filter.StartDate)
	}
	if filter.EndDate != nil {
		query = query.Where("orders.created_at <= ?", filter.EndDate)
	}
	if filter.CustomerID != nil {
		query = query.Where("orders.customer_id = ?", *filter.CustomerID)
	}
	if filter.Keyword != "" {
		query = query.Where("orders.order_code LIKE ?", "%"+filter.Keyword+"%")
	}
	return query
}

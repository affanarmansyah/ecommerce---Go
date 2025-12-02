package order

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go-api/internal/domain/order"
	"go-api/internal/domain/product"
	"go-api/internal/domain/user"

	"github.com/google/uuid"
)

type OrderUseCase struct {
	orderRepo   order.Repository
	productRepo product.Repository
	userRepo    user.Repository
}

// NewOrderUseCase creates new order use case
func NewOrderUseCase(
	orderRepo order.Repository,
	productRepo product.Repository,
	userRepo user.Repository,
) *OrderUseCase {
	return &OrderUseCase{
		orderRepo:   orderRepo,
		productRepo: productRepo,
		userRepo:    userRepo,
	}
}

// CreateOrder creates a new order
func (uc *OrderUseCase) CreateOrder(ctx context.Context, customerID int, req CreateOrderRequest) (*OrderResponse, error) {
	// Validate items not empty
	if len(req.Items) == 0 {
		return nil, errors.New("order must contain at least one item")
	}

	// Generate unique order code
	orderCode := fmt.Sprintf("ORD-%s", uuid.New().String()[:8])

	// Create order
	newOrder := &order.Order{
		CustomerID: customerID,
		OrderCode:  orderCode,
		OrderItems: make([]order.OrderItem, 0),
	}

	// Process each item
	for _, itemReq := range req.Items {
		// Get product
		prod, err := uc.productRepo.GetByID(ctx, itemReq.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product %d not found", itemReq.ProductID)
		}

		// Check stock
		if prod.Stock < itemReq.Quantity {
			return nil, fmt.Errorf("insufficient stock for product %s (available: %d, requested: %d)",
				prod.Name, prod.Stock, itemReq.Quantity)
		}

		// Reduce stock
		prod.Stock -= itemReq.Quantity
		if err := uc.productRepo.Update(ctx, prod); err != nil {
			return nil, fmt.Errorf("failed to update product stock: %w", err)
		}

		// Add order item
		newOrder.OrderItems = append(newOrder.OrderItems, order.OrderItem{
			ProductID: itemReq.ProductID,
			Quantity:  itemReq.Quantity,
		})
	}

	// Save order
	if err := uc.orderRepo.Create(ctx, newOrder); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Get customer info
	customer, _ := uc.userRepo.GetByID(ctx, customerID)
	customerName := customer.Email

	// Build response
	return uc.buildOrderResponse(newOrder, customerName), nil
}

// GetOrderByID retrieves order by ID
func (uc *OrderUseCase) GetOrderByID(ctx context.Context, orderID int, requestUserID int, requestRoleID int) (*OrderResponse, error) {
	o, err := uc.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	// Check authorization (customer can only view their own orders)
	if requestRoleID == user.RoleCustomer && o.CustomerID != requestUserID {
		return nil, order.ErrUnauthorizedAccess
	}

	// Get customer info
	customer, _ := uc.userRepo.GetByID(ctx, o.CustomerID)
	customerName := customer.Email

	return uc.buildOrderResponse(o, customerName), nil
}

// GetAllOrders retrieves all orders with filters
func (uc *OrderUseCase) GetAllOrders(ctx context.Context, req OrderFilterRequest, requestUserID int, requestRoleID int) ([]OrderResponse, int64, int, int, error) {
	// Parse dates
	var startDate, endDate *time.Time
	if req.StartDate != "" {
		parsed, err := time.Parse("2006-01-02", req.StartDate)
		if err != nil {
			return nil, 0, 0, 0, errors.New("invalid start_date format. Use: YYYY-MM-DD")
		}
		startDate = &parsed
	}
	if req.EndDate != "" {
		parsed, err := time.Parse("2006-01-02", req.EndDate)
		if err != nil {
			return nil, 0, 0, 0, errors.New("invalid end_date format. Use: YYYY-MM-DD")
		}
		endOfDay := parsed.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
		endDate = &endOfDay
	}

	// Set default pagination
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	// Build filter
	filter := order.FilterParams{
		StartDate:   startDate,
		EndDate:     endDate,
		ProductCode: req.ProductCode,
		Keyword:     req.Keyword,
		Page:        req.Page,
		PageSize:    req.PageSize,
	}

	// If customer, only show their orders
	if requestRoleID == user.RoleCustomer {
		filter.CustomerID = &requestUserID
	} else if req.CustomerID > 0 {
		// Admin can filter by specific customer
		filter.CustomerID = &req.CustomerID
	}

	// Get orders
	var orders []order.Order
	var total int64
	var err error

	if req.ProductCode != "" {
		orders, total, err = uc.orderRepo.GetOrdersByProductCode(ctx, req.ProductCode, filter)
	} else {
		orders, total, err = uc.orderRepo.GetAll(ctx, filter)
	}

	if err != nil {
		return nil, 0, 0, 0, fmt.Errorf("failed to get orders: %w", err)
	}

	// Map to response
	orderResponses := make([]OrderResponse, len(orders))
	for i, o := range orders {
		customer, _ := uc.userRepo.GetByID(ctx, o.CustomerID)
		customerName := customer.Email
		orderResponses[i] = *uc.buildOrderResponse(&o, customerName)
	}

	return orderResponses, total, req.Page, req.PageSize, nil
}

// buildOrderResponse builds order response with product details
func (uc *OrderUseCase) buildOrderResponse(o *order.Order, customerName string) *OrderResponse {
	items := make([]OrderItemResponse, len(o.OrderItems))
	for i, item := range o.OrderItems {
		prod, _ := uc.productRepo.GetByID(context.Background(), item.ProductID)
		items[i] = OrderItemResponse{
			OrderItemID: item.OrderItemID,
			ProductID:   item.ProductID,
			ProductCode: prod.ProductCode,
			ProductName: prod.Name,
			Quantity:    item.Quantity,
		}
	}

	return &OrderResponse{
		OrderID:      o.OrderID,
		OrderCode:    o.OrderCode,
		CustomerID:   o.CustomerID,
		CustomerName: customerName,
		TotalItems:   o.CalculateTotalItems(),
		Items:        items,
		CreatedAt:    o.CreatedAt,
		UpdatedAt:    o.UpdatedAt,
	}
}

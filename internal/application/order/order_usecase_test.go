package order_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"go-api/internal/application/order"
	domainOrder "go-api/internal/domain/order"
	domainProduct "go-api/internal/domain/product"
	domainUser "go-api/internal/domain/user"
)

// ========================================
// TEST 1: CreateOrder - Success (Happy Path)
// ========================================
// Tujuan: Test flow lengkap create order
// Real scenario: User checkout dengan 2 products
// Expected: Stock berkurang, order tersimpan
func TestOrderUseCase_CreateOrder_Success(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrderRepo := domainOrder.NewMockRepository(ctrl)
	mockProductRepo := domainProduct.NewMockRepository(ctrl)
	mockUserRepo := domainUser.NewMockRepository(ctrl)

	usecase := order.NewOrderUseCase(mockOrderRepo, mockProductRepo, mockUserRepo)

	ctx := context.Background()
	customerID := 1
	req := order.CreateOrderRequest{
		Items: []order.OrderItemRequest{
			{ProductID: 1, Quantity: 2},
			{ProductID: 2, Quantity: 1},
		},
	}

	// Mock products
	product1 := &domainProduct.Product{
		ProductID:   1,
		ProductCode: "P001",
		Name:        "Laptop",
		Stock:       10, // Stock cukup
	}
	product2 := &domainProduct.Product{
		ProductID:   2,
		ProductCode: "P002",
		Name:        "Mouse",
		Stock:       20,
	}

	// Mock customer
	customer := &domainUser.User{
		UserID: 1,
		Email:  "customer@example.com",
		RoleID: domainUser.RoleCustomer,
	}

	// === EXPECTATIONS (Ini yang bikin test ini POWERFUL!) ===

	// 1. Get Product 1
	mockProductRepo.EXPECT().
		GetByID(ctx, 1).
		Return(product1, nil).
		Times(1)

	// 2. Update Product 1 stock (10 - 2 = 8)
	mockProductRepo.EXPECT().
		Update(ctx, gomock.Any()).
		DoAndReturn(func(ctx context.Context, p *domainProduct.Product) error {
			assert.Equal(t, 8, p.Stock, "Product 1 stock should be reduced to 8")
			return nil
		}).
		Times(1)

	// 3. Get Product 2
	mockProductRepo.EXPECT().
		GetByID(ctx, 2).
		Return(product2, nil).
		Times(1)

	// 4. Update Product 2 stock (20 - 1 = 19)
	mockProductRepo.EXPECT().
		Update(ctx, gomock.Any()).
		DoAndReturn(func(ctx context.Context, p *domainProduct.Product) error {
			assert.Equal(t, 19, p.Stock, "Product 2 stock should be reduced to 19")
			return nil
		}).
		Times(1)

	// 5. Create Order
	mockOrderRepo.EXPECT().
		Create(ctx, gomock.Any()).
		DoAndReturn(func(ctx context.Context, o *domainOrder.Order) error {
			// Verify order structure
			assert.Equal(t, customerID, o.CustomerID)
			assert.NotEmpty(t, o.OrderCode, "Order code should be generated")
			assert.Len(t, o.OrderItems, 2, "Should have 2 items")

			// Simulate DB behavior
			o.OrderID = 1
			o.CreatedAt = time.Now()
			o.UpdatedAt = time.Now()
			return nil
		}).
		Times(1)

	// 6. Get Customer info
	mockUserRepo.EXPECT().
		GetByID(ctx, customerID).
		Return(customer, nil).
		Times(1)

	// 7. buildOrderResponse calls GetByID for each product
	mockProductRepo.EXPECT().
		GetByID(gomock.Any(), 1).
		Return(product1, nil).
		Times(1)

	mockProductRepo.EXPECT().
		GetByID(gomock.Any(), 2).
		Return(product2, nil).
		Times(1)

	// === EXECUTE ===
	result, err := usecase.CreateOrder(ctx, customerID, req)

	// === ASSERT ===
	assert.NoError(t, err, "Should not return error")
	assert.NotNil(t, result, "Result should not be nil")
	assert.Equal(t, 1, result.OrderID)
	assert.NotEmpty(t, result.OrderCode)
	assert.Equal(t, "customer@example.com", result.CustomerName)
	assert.Equal(t, 3, result.TotalItems, "Total items should be 2 + 1 = 3")
	assert.Len(t, result.Items, 2)
}

// ========================================
// TEST 2: CreateOrder - Empty Items
// ========================================
// Tujuan: Test business rule - order harus punya minimal 1 item
// Real scenario: User submit empty cart
// Expected: Return error, TIDAK panggil database
func TestOrderUseCase_CreateOrder_EmptyItems(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrderRepo := domainOrder.NewMockRepository(ctrl)
	mockProductRepo := domainProduct.NewMockRepository(ctrl)
	mockUserRepo := domainUser.NewMockRepository(ctrl)

	usecase := order.NewOrderUseCase(mockOrderRepo, mockProductRepo, mockUserRepo)

	ctx := context.Background()
	customerID := 1
	req := order.CreateOrderRequest{
		Items: []order.OrderItemRequest{}, // EMPTY!
	}

	// NO EXPECTATIONS - tidak boleh ada database call!

	// Execute
	result, err := usecase.CreateOrder(ctx, customerID, req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "at least one item")
}

// ========================================
// TEST 3: CreateOrder - Product Not Found
// ========================================
// Tujuan: Test handling product tidak ada
// Real scenario: User add product yang sudah dihapus
// Expected: Return error, rollback tidak jadi create order
func TestOrderUseCase_CreateOrder_ProductNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrderRepo := domainOrder.NewMockRepository(ctrl)
	mockProductRepo := domainProduct.NewMockRepository(ctrl)
	mockUserRepo := domainUser.NewMockRepository(ctrl)

	usecase := order.NewOrderUseCase(mockOrderRepo, mockProductRepo, mockUserRepo)

	ctx := context.Background()
	customerID := 1
	req := order.CreateOrderRequest{
		Items: []order.OrderItemRequest{
			{ProductID: 999, Quantity: 1}, // Product tidak ada
		},
	}

	// Mock: product not found
	mockProductRepo.EXPECT().
		GetByID(ctx, 999).
		Return(nil, domainProduct.ErrProductNotFound).
		Times(1)

	// Order.Create TIDAK boleh dipanggil!

	// Execute
	result, err := usecase.CreateOrder(ctx, customerID, req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "not found")
}

// ========================================
// TEST 4: CreateOrder - Insufficient Stock
// ========================================
// Tujuan: Test stock validation
// Real scenario: User order quantity > available stock
// Expected: Return error dengan detail stock
func TestOrderUseCase_CreateOrder_InsufficientStock(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrderRepo := domainOrder.NewMockRepository(ctrl)
	mockProductRepo := domainProduct.NewMockRepository(ctrl)
	mockUserRepo := domainUser.NewMockRepository(ctrl)

	usecase := order.NewOrderUseCase(mockOrderRepo, mockProductRepo, mockUserRepo)

	ctx := context.Background()
	customerID := 1
	req := order.CreateOrderRequest{
		Items: []order.OrderItemRequest{
			{ProductID: 1, Quantity: 100}, // Request 100, tapi stock cuma 10
		},
	}

	// Mock product dengan stock terbatas
	product1 := &domainProduct.Product{
		ProductID:   1,
		ProductCode: "P001",
		Name:        "Laptop",
		Stock:       10, // Stock tidak cukup!
	}

	// Expectations
	mockProductRepo.EXPECT().
		GetByID(ctx, 1).
		Return(product1, nil).
		Times(1)

	// Update & Create TIDAK dipanggil karena validation fail

	// Execute
	result, err := usecase.CreateOrder(ctx, customerID, req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "insufficient stock")
	assert.Contains(t, err.Error(), "available: 10")
	assert.Contains(t, err.Error(), "requested: 100")
}

// ========================================
// TEST 5: GetOrderByID - Success (Admin)
// ========================================
// Tujuan: Test admin bisa lihat semua order
func TestOrderUseCase_GetOrderByID_Success_Admin(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrderRepo := domainOrder.NewMockRepository(ctrl)
	mockProductRepo := domainProduct.NewMockRepository(ctrl)
	mockUserRepo := domainUser.NewMockRepository(ctrl)

	usecase := order.NewOrderUseCase(mockOrderRepo, mockProductRepo, mockUserRepo)

	ctx := context.Background()
	orderID := 1
	requestUserID := 99                   // Admin user
	requestRoleID := domainUser.RoleAdmin // ADMIN

	// Mock order
	mockOrder := &domainOrder.Order{
		OrderID:    1,
		CustomerID: 1, // Berbeda dengan requestUserID
		OrderCode:  "ORD-12345678",
		OrderItems: []domainOrder.OrderItem{
			{OrderItemID: 1, ProductID: 1, Quantity: 2},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	customer := &domainUser.User{
		UserID: 1,
		Email:  "customer@example.com",
	}

	product := &domainProduct.Product{
		ProductID:   1,
		ProductCode: "P001",
		Name:        "Laptop",
		Stock:       10,
	}

	// Expectations
	mockOrderRepo.EXPECT().
		GetByID(ctx, orderID).
		Return(mockOrder, nil).
		Times(1)

	mockUserRepo.EXPECT().
		GetByID(ctx, 1).
		Return(customer, nil).
		Times(1)

	mockProductRepo.EXPECT().
		GetByID(gomock.Any(), 1).
		Return(product, nil).
		Times(1)

	// Execute
	result, err := usecase.GetOrderByID(ctx, orderID, requestUserID, requestRoleID)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, result.OrderID)
	assert.Equal(t, "customer@example.com", result.CustomerName)
}

// ========================================
// TEST 6: GetOrderByID - Unauthorized (Customer)
// ========================================
// Tujuan: Test customer tidak bisa lihat order customer lain
// Real scenario: Security - prevent data leak
func TestOrderUseCase_GetOrderByID_Unauthorized_Customer(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrderRepo := domainOrder.NewMockRepository(ctrl)
	mockProductRepo := domainProduct.NewMockRepository(ctrl)
	mockUserRepo := domainUser.NewMockRepository(ctrl)

	usecase := order.NewOrderUseCase(mockOrderRepo, mockProductRepo, mockUserRepo)

	ctx := context.Background()
	orderID := 1
	requestUserID := 99                      // Customer trying to access
	requestRoleID := domainUser.RoleCustomer // CUSTOMER

	// Mock order milik customer lain
	mockOrder := &domainOrder.Order{
		OrderID:    1,
		CustomerID: 1, // BERBEDA dengan requestUserID (99)
		OrderCode:  "ORD-12345678",
	}

	// Expectations
	mockOrderRepo.EXPECT().
		GetByID(ctx, orderID).
		Return(mockOrder, nil).
		Times(1)

	// Execute
	result, err := usecase.GetOrderByID(ctx, orderID, requestUserID, requestRoleID)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, domainOrder.ErrUnauthorizedAccess, err)
}

// ========================================
// TEST 7: GetOrderByID - Success (Customer Own Order)
// ========================================
// Tujuan: Test customer bisa lihat order milik sendiri
func TestOrderUseCase_GetOrderByID_Success_CustomerOwnOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrderRepo := domainOrder.NewMockRepository(ctrl)
	mockProductRepo := domainProduct.NewMockRepository(ctrl)
	mockUserRepo := domainUser.NewMockRepository(ctrl)

	usecase := order.NewOrderUseCase(mockOrderRepo, mockProductRepo, mockUserRepo)

	ctx := context.Background()
	orderID := 1
	requestUserID := 1 // Customer ID
	requestRoleID := domainUser.RoleCustomer

	// Mock order milik customer sendiri
	mockOrder := &domainOrder.Order{
		OrderID:    1,
		CustomerID: 1, // SAMA dengan requestUserID
		OrderCode:  "ORD-12345678",
		OrderItems: []domainOrder.OrderItem{
			{OrderItemID: 1, ProductID: 1, Quantity: 2},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	customer := &domainUser.User{
		UserID: 1,
		Email:  "customer@example.com",
	}

	product := &domainProduct.Product{
		ProductID:   1,
		ProductCode: "P001",
		Name:        "Laptop",
		Stock:       10,
	}

	// Expectations
	mockOrderRepo.EXPECT().
		GetByID(ctx, orderID).
		Return(mockOrder, nil).
		Times(1)

	mockUserRepo.EXPECT().
		GetByID(ctx, 1).
		Return(customer, nil).
		Times(1)

	mockProductRepo.EXPECT().
		GetByID(gomock.Any(), 1).
		Return(product, nil).
		Times(1)

	// Execute
	result, err := usecase.GetOrderByID(ctx, orderID, requestUserID, requestRoleID)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, result.OrderID)
}

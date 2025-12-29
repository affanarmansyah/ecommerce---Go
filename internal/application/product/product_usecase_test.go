package product_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"go-api/internal/application/product"
	domainProduct "go-api/internal/domain/product"
)

// ========================================
// TEST 1: CreateProduct - Success Case
// ========================================
// Tujuan: Verify happy path - product berhasil dibuat
// Real scenario: User create product baru, semua validasi pass
func TestProductUseCase_CreateProduct_Success(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := domainProduct.NewMockRepository(ctrl)
	usecase := product.NewProductUseCase(mockRepo)

	ctx := context.Background()
	req := product.CreateProductRequest{
		ProductCode: "P001",
		Name:        "Laptop Gaming",
		Stock:       10,
	}

	// Mock expectations
	// 1. Check product code (harus false = tidak ada duplicate)
	mockRepo.EXPECT().
		ExistsByCode(ctx, "P001").
		Return(false, nil).
		Times(1)

	// 2. Create product
	mockRepo.EXPECT().
		Create(ctx, gomock.Any()). // gomock.Any() karena kita tidak peduli exact pointer
		DoAndReturn(func(ctx context.Context, p *domainProduct.Product) error {
			// Simulate database behavior (set auto-generated ID & timestamps)
			p.ProductID = 1
			p.CreatedAt = time.Now()
			p.UpdatedAt = time.Now()
			return nil
		}).
		Times(1)

	// Execute
	result, err := usecase.CreateProduct(ctx, req)

	// Assert
	assert.NoError(t, err, "Should not return error")
	assert.NotNil(t, result, "Result should not be nil")
	assert.Equal(t, 1, result.ProductID, "Product ID should be set")
	assert.Equal(t, "P001", result.ProductCode)
	assert.Equal(t, "Laptop Gaming", result.Name)
	assert.Equal(t, 10, result.Stock)
	assert.True(t, result.IsAvailable, "Product with stock > 0 should be available")
}

// ========================================
// TEST 2: CreateProduct - Duplicate Code Error
// ========================================
// Tujuan: Test business rule - product code must be unique
// Real scenario: User coba create product dengan code yang sudah ada
// Expected: Return error, TIDAK panggil Create()
func TestProductUseCase_CreateProduct_DuplicateCode(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := domainProduct.NewMockRepository(ctrl)
	usecase := product.NewProductUseCase(mockRepo)

	ctx := context.Background()
	req := product.CreateProductRequest{
		ProductCode: "P001",
		Name:        "Laptop",
		Stock:       5,
	}

	// Mock: ExistsByCode return TRUE (duplicate!)
	mockRepo.EXPECT().
		ExistsByCode(ctx, "P001").
		Return(true, nil).
		Times(1)

	// Create() TIDAK boleh dipanggil!
	// mockRepo.EXPECT().Create(...) // NO EXPECTATION = will fail if called

	// Execute
	result, err := usecase.CreateProduct(ctx, req)

	// Assert
	assert.Error(t, err, "Should return error for duplicate code")
	assert.Nil(t, result, "Result should be nil")
	assert.Contains(t, err.Error(), "already exists", "Error message should mention duplicate")
}

// ========================================
// TEST 3: CreateProduct - Database Error on Check
// ========================================
// Tujuan: Test error handling saat database bermasalah
// Real scenario: Database down, connection timeout, dll
func TestProductUseCase_CreateProduct_DBErrorOnCheck(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := domainProduct.NewMockRepository(ctrl)
	usecase := product.NewProductUseCase(mockRepo)

	ctx := context.Background()
	req := product.CreateProductRequest{
		ProductCode: "P001",
		Name:        "Laptop",
		Stock:       5,
	}

	// Mock: ExistsByCode return error (DB down!)
	dbError := errors.New("database connection timeout")
	mockRepo.EXPECT().
		ExistsByCode(ctx, "P001").
		Return(false, dbError).
		Times(1)

	// Execute
	result, err := usecase.CreateProduct(ctx, req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to check product code")
}

// ========================================
// TEST 4: GetProductByID - Success
// ========================================
// Tujuan: Test retrieve product by ID
// Real scenario: User view product detail
func TestProductUseCase_GetProductByID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := domainProduct.NewMockRepository(ctrl)
	usecase := product.NewProductUseCase(mockRepo)

	ctx := context.Background()
	productID := 1

	// Mock data
	mockProduct := &domainProduct.Product{
		ProductID:   1,
		ProductCode: "P001",
		Name:        "Laptop Gaming",
		Stock:       10,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Mock expectation
	mockRepo.EXPECT().
		GetByID(ctx, productID).
		Return(mockProduct, nil).
		Times(1)

	// Execute
	result, err := usecase.GetProductByID(ctx, productID)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, mockProduct.ProductID, result.ProductID)
	assert.Equal(t, mockProduct.Name, result.Name)
	assert.True(t, result.IsAvailable)
}

// ========================================
// TEST 5: GetProductByID - Not Found
// ========================================
// Tujuan: Test handling product tidak ditemukan
// Real scenario: User request product ID yang tidak ada
func TestProductUseCase_GetProductByID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := domainProduct.NewMockRepository(ctrl)
	usecase := product.NewProductUseCase(mockRepo)

	ctx := context.Background()
	productID := 999

	// Mock: return error not found
	notFoundError := domainProduct.ErrProductNotFound
	mockRepo.EXPECT().
		GetByID(ctx, productID).
		Return(nil, notFoundError).
		Times(1)

	// Execute
	result, err := usecase.GetProductByID(ctx, productID)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, notFoundError, err)
}

// ========================================
// TEST 6: UpdateProduct - Success
// ========================================
// Tujuan: Test update product dengan code baru (tidak duplicate)
func TestProductUseCase_UpdateProduct_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := domainProduct.NewMockRepository(ctrl)
	usecase := product.NewProductUseCase(mockRepo)

	ctx := context.Background()
	productID := 1
	req := product.UpdateProductRequest{
		ProductCode: "P002", // Code baru
		Name:        "Updated Laptop",
		Stock:       20,
	}

	// Mock existing product
	existingProduct := &domainProduct.Product{
		ProductID:   1,
		ProductCode: "P001", // Code lama
		Name:        "Old Laptop",
		Stock:       10,
	}

	// Expectations
	// 1. Get existing product
	mockRepo.EXPECT().
		GetByID(ctx, productID).
		Return(existingProduct, nil).
		Times(1)

	// 2. Check new code tidak duplicate
	mockRepo.EXPECT().
		ExistsByCodeExcludingID(ctx, "P002", productID).
		Return(false, nil).
		Times(1)

	// 3. Update product
	mockRepo.EXPECT().
		Update(ctx, gomock.Any()).
		DoAndReturn(func(ctx context.Context, p *domainProduct.Product) error {
			// Verify updated fields
			assert.Equal(t, "P002", p.ProductCode)
			assert.Equal(t, "Updated Laptop", p.Name)
			assert.Equal(t, 20, p.Stock)
			return nil
		}).
		Times(1)

	// Execute
	result, err := usecase.UpdateProduct(ctx, productID, req)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "P002", result.ProductCode)
	assert.Equal(t, "Updated Laptop", result.Name)
}

// ========================================
// TEST 7: UpdateProduct - Duplicate Code
// ========================================
// Tujuan: Test validation saat update dengan code yang sudah dipakai product lain
func TestProductUseCase_UpdateProduct_DuplicateCode(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := domainProduct.NewMockRepository(ctrl)
	usecase := product.NewProductUseCase(mockRepo)

	ctx := context.Background()
	productID := 1
	req := product.UpdateProductRequest{
		ProductCode: "P999", // Code yang sudah dipakai product lain
		Name:        "Laptop",
		Stock:       10,
	}

	existingProduct := &domainProduct.Product{
		ProductID:   1,
		ProductCode: "P001",
		Name:        "Old Laptop",
		Stock:       10,
	}

	// Expectations
	mockRepo.EXPECT().
		GetByID(ctx, productID).
		Return(existingProduct, nil).
		Times(1)

	// Check return TRUE (duplicate!)
	mockRepo.EXPECT().
		ExistsByCodeExcludingID(ctx, "P999", productID).
		Return(true, nil).
		Times(1)

	// Update TIDAK boleh dipanggil
	// mockRepo.EXPECT().Update(...) // NO EXPECTATION

	// Execute
	result, err := usecase.UpdateProduct(ctx, productID, req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "already exists")
}

// ========================================
// TEST 8: DeleteProduct - Success
// ========================================
func TestProductUseCase_DeleteProduct_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := domainProduct.NewMockRepository(ctrl)
	usecase := product.NewProductUseCase(mockRepo)

	ctx := context.Background()
	productID := 1

	mockProduct := &domainProduct.Product{
		ProductID:   1,
		ProductCode: "P001",
		Name:        "Laptop",
		Stock:       10,
	}

	// Expectations
	mockRepo.EXPECT().
		GetByID(ctx, productID).
		Return(mockProduct, nil).
		Times(1)

	mockRepo.EXPECT().
		Delete(ctx, productID).
		Return(nil).
		Times(1)

	// Execute
	err := usecase.DeleteProduct(ctx, productID)

	// Assert
	assert.NoError(t, err)
}

// ========================================
// TEST 9: DeleteProduct - Not Found
// ========================================
func TestProductUseCase_DeleteProduct_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := domainProduct.NewMockRepository(ctrl)
	usecase := product.NewProductUseCase(mockRepo)

	ctx := context.Background()
	productID := 999

	// Mock: product tidak ada
	mockRepo.EXPECT().
		GetByID(ctx, productID).
		Return(nil, domainProduct.ErrProductNotFound).
		Times(1)

	// Delete TIDAK dipanggil karena product tidak ada
	// mockRepo.EXPECT().Delete(...) // NO EXPECTATION

	// Execute
	err := usecase.DeleteProduct(ctx, productID)

	// Assert
	assert.Error(t, err)
	assert.Equal(t, domainProduct.ErrProductNotFound, err)
}

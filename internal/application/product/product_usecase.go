package product

// Tujuan: Koordinasi business logic (validasi, transform data, panggil repo)
import (
	"context"
	"errors"
	"fmt"
	"time"

	"go-api/internal/domain/product"
)

type ProductUseCase struct {
	productRepo product.Repository
}

// NewProductUseCase creates new product use case
func NewProductUseCase(productRepo product.Repository) *ProductUseCase {
	return &ProductUseCase{
		productRepo: productRepo,
	}
}

// CreateProduct creates a new product
func (uc *ProductUseCase) CreateProduct(ctx context.Context, req CreateProductRequest) (*ProductResponse, error) {
	// Check if product code already exists
	exists, err := uc.productRepo.ExistsByCode(ctx, req.ProductCode)
	if err != nil {
		return nil, fmt.Errorf("failed to check product code: %w", err)
	}
	if exists {
		return nil, errors.New("product code already exists")
	}

	// Create product
	newProduct := &product.Product{
		ProductCode: req.ProductCode,
		Name:        req.Name,
		Stock:       req.Stock,
	}

	if err := uc.productRepo.Create(ctx, newProduct); err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	return &ProductResponse{
		ProductID:   newProduct.ProductID,
		ProductCode: newProduct.ProductCode,
		Name:        newProduct.Name,
		Stock:       newProduct.Stock,
		IsAvailable: newProduct.IsAvailable(),
		CreatedAt:   newProduct.CreatedAt,
		UpdatedAt:   newProduct.UpdatedAt,
	}, nil
}

// GetProductByID retrieves product by ID
func (uc *ProductUseCase) GetProductByID(ctx context.Context, productID int) (*ProductResponse, error) {
	p, err := uc.productRepo.GetByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	return &ProductResponse{
		ProductID:   p.ProductID,
		ProductCode: p.ProductCode,
		Name:        p.Name,
		Stock:       p.Stock,
		IsAvailable: p.IsAvailable(),
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}, nil
}

// GetAllProducts retrieves all products with filters
func (uc *ProductUseCase) GetAllProducts(ctx context.Context, req ProductFilterRequest) ([]ProductResponse, int64, int, int, error) {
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
		// Set to end of day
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
	filter := product.FilterParams{
		StartDate:   startDate,
		EndDate:     endDate,
		ProductCode: req.ProductCode,
		Keyword:     req.Keyword,
		Page:        req.Page,
		PageSize:    req.PageSize,
	}

	// Get products
	products, total, err := uc.productRepo.GetAll(ctx, filter)
	if err != nil {
		return nil, 0, 0, 0, fmt.Errorf("failed to get products: %w", err)
	}

	// Map to response
	productResponses := make([]ProductResponse, len(products))
	for i, p := range products {
		productResponses[i] = ProductResponse{
			ProductID:   p.ProductID,
			ProductCode: p.ProductCode,
			Name:        p.Name,
			Stock:       p.Stock,
			IsAvailable: p.IsAvailable(),
			CreatedAt:   p.CreatedAt,
			UpdatedAt:   p.UpdatedAt,
		}
	}

	return productResponses, total, req.Page, req.PageSize, nil
}

// UpdateProduct updates product data
func (uc *ProductUseCase) UpdateProduct(ctx context.Context, productID int, req UpdateProductRequest) (*ProductResponse, error) {
	// Get existing product
	p, err := uc.productRepo.GetByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	// Check if new product code already exists (excluding current product)
	if req.ProductCode != p.ProductCode {
		exists, err := uc.productRepo.ExistsByCodeExcludingID(ctx, req.ProductCode, productID)
		if err != nil {
			return nil, fmt.Errorf("failed to check product code: %w", err)
		}
		if exists {
			return nil, errors.New("product code already exists")
		}
	}

	// Update product
	p.ProductCode = req.ProductCode
	p.Name = req.Name
	p.Stock = req.Stock

	if err := uc.productRepo.Update(ctx, p); err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	return &ProductResponse{
		ProductID:   p.ProductID,
		ProductCode: p.ProductCode,
		Name:        p.Name,
		Stock:       p.Stock,
		IsAvailable: p.IsAvailable(),
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}, nil
}

// DeleteProduct deletes product by ID
func (uc *ProductUseCase) DeleteProduct(ctx context.Context, productID int) error {
	// Check if product exists
	_, err := uc.productRepo.GetByID(ctx, productID)
	if err != nil {
		return err
	}

	// Delete product
	if err := uc.productRepo.Delete(ctx, productID); err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	return nil
}

// **Flow CreateProduct:**
// 1. Handler terima request dari user
// 2. Handler panggil: useCase.CreateProduct(req)
// 3. Use case:
//    a. Cek product code unique
//    b. Transform DTO → Entity
//    c. Panggil repo.Create()
//    d. Transform Entity → Response
// 4. Return response ke handler
// 5. Handler kirim JSON ke user

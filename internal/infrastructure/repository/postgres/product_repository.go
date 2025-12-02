package postgres

// Tujuan: Implementasi NYATA dari interface (query database)
import (
	"context"
	"errors"
	"fmt"

	"go-api/internal/domain/product"

	"gorm.io/gorm"
)

type productRepository struct {
	db *gorm.DB
}

// NewProductRepository creates new product repository
func NewProductRepository(db *gorm.DB) product.Repository {
	return &productRepository{db: db}
}

// Create creates a new product
func (r *productRepository) Create(ctx context.Context, p *product.Product) error {
	if err := r.db.WithContext(ctx).Create(p).Error; err != nil {
		return fmt.Errorf("failed to create product: %w", err)
	}
	return nil
}

// GetByID retrieves product by ID
func (r *productRepository) GetByID(ctx context.Context, productID int) (*product.Product, error) {
	var p product.Product
	if err := r.db.WithContext(ctx).First(&p, productID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, product.ErrProductNotFound
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}
	return &p, nil
}

// GetByCode retrieves product by code
func (r *productRepository) GetByCode(ctx context.Context, code string) (*product.Product, error) {
	var p product.Product
	if err := r.db.WithContext(ctx).Where("product_code = ?", code).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, product.ErrProductNotFound
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}
	return &p, nil
}

// GetAll retrieves all products with filters
func (r *productRepository) GetAll(ctx context.Context, filter product.FilterParams) ([]product.Product, int64, error) {
	var products []product.Product
	var total int64

	query := r.db.WithContext(ctx).Model(&product.Product{})

	// Apply filters
	if filter.StartDate != nil {
		query = query.Where("created_at >= ?", filter.StartDate)
	}
	if filter.EndDate != nil {
		query = query.Where("created_at <= ?", filter.EndDate)
	}
	if filter.ProductCode != "" {
		query = query.Where("product_code ILIKE ?", "%"+filter.ProductCode+"%")
	}
	if filter.Keyword != "" {
		query = query.Where("name ILIKE ? OR product_code ILIKE ?",
			"%"+filter.Keyword+"%", "%"+filter.Keyword+"%")
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count products: %w", err)
	}

	// Apply pagination
	if filter.Page > 0 && filter.PageSize > 0 {
		offset := (filter.Page - 1) * filter.PageSize
		query = query.Offset(offset).Limit(filter.PageSize)
	}

	// Execute query
	if err := query.Order("created_at DESC").Find(&products).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get products: %w", err)
	}

	return products, total, nil
}

// Update updates product data
func (r *productRepository) Update(ctx context.Context, p *product.Product) error {
	if err := r.db.WithContext(ctx).Save(p).Error; err != nil {
		return fmt.Errorf("failed to update product: %w", err)
	}
	return nil
}

// Delete deletes product by ID
func (r *productRepository) Delete(ctx context.Context, productID int) error {
	if err := r.db.WithContext(ctx).Delete(&product.Product{}, productID).Error; err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}
	return nil
}

// ExistsByCode checks if product code already exists
func (r *productRepository) ExistsByCode(ctx context.Context, code string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&product.Product{}).
		Where("product_code = ?", code).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check product code: %w", err)
	}
	return count > 0, nil
}

// ExistsByCodeExcludingID checks if product code exists excluding specific product ID
func (r *productRepository) ExistsByCodeExcludingID(ctx context.Context, code string, productID int) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&product.Product{}).
		Where("product_code = ? AND product_id != ?", code, productID).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check product code: %w", err)
	}
	return count > 0, nil
}

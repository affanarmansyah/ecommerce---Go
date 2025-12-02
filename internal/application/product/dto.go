package product

// Tujuan: Define struktur request & response API
import "time"

// CreateProductRequest represents create product request
type CreateProductRequest struct {
	ProductCode string `json:"product_code" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Stock       int    `json:"stock" binding:"required,min=0"`
}

// UpdateProductRequest represents update product request
type UpdateProductRequest struct {
	ProductCode string `json:"product_code" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Stock       int    `json:"stock" binding:"required,min=0"`
}

// ProductResponse represents product data in response
type ProductResponse struct {
	ProductID   int       `json:"product_id"`
	ProductCode string    `json:"product_code"`
	Name        string    `json:"name"`
	Stock       int       `json:"stock"`
	IsAvailable bool      `json:"is_available"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ProductFilterRequest represents product filter request
type ProductFilterRequest struct {
	StartDate   string `form:"start_date"` // Format: 2006-01-02
	EndDate     string `form:"end_date"`   // Format: 2006-01-02
	ProductCode string `form:"product_code"`
	Keyword     string `form:"keyword"`
	Page        int    `form:"page"`
	PageSize    int    `form:"page_size"`
}

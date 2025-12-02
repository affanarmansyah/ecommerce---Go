package product

//  Define struktur data Product
import (
	"time"
)

// Product represents product entity
type Product struct {
	ProductID   int       `gorm:"column:product_id;primaryKey;autoIncrement" json:"product_id"`
	ProductCode string    `gorm:"column:product_code;size:50;unique;not null" json:"product_code"`
	Name        string    `gorm:"column:name;size:200;not null" json:"name"`
	Stock       int       `gorm:"column:stock;not null;default:0" json:"stock"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// TableName overrides default table name
func (Product) TableName() string {
	return "products"
}

// IsAvailable checks if product has stock
func (p *Product) IsAvailable() bool {
	return p.Stock > 0
}

// ReduceStock reduces product stock
func (p *Product) ReduceStock(quantity int) error {
	if p.Stock < quantity {
		return ErrInsufficientStock
	}
	p.Stock -= quantity
	return nil
}

// AddStock adds product stock
func (p *Product) AddStock(quantity int) {
	p.Stock += quantity
}

// Custom errors
var (
	ErrInsufficientStock = &ProductError{Message: "insufficient stock"}
	ErrProductNotFound   = &ProductError{Message: "product not found"}
)

type ProductError struct {
	Message string
}

func (e *ProductError) Error() string {
	return e.Message
}

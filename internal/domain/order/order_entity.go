package order

import (
	"time"
)

// Order represents order entity
type Order struct {
	OrderID    int       `gorm:"column:order_id;primaryKey;autoIncrement" json:"order_id"`
	CustomerID int       `gorm:"column:customer_id;not null" json:"customer_id"`
	OrderCode  string    `gorm:"column:order_code;size:50;unique;not null" json:"order_code"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`

	// Relations
	OrderItems []OrderItem `gorm:"foreignKey:OrderID;references:OrderID" json:"order_items,omitempty"`
}

// TableName overrides default table name
func (Order) TableName() string {
	return "orders"
}

// OrderItem represents order item entity
type OrderItem struct {
	OrderItemID int `gorm:"column:order_item_id;primaryKey;autoIncrement" json:"order_item_id"`
	OrderID     int `gorm:"column:order_id;not null" json:"order_id"`
	ProductID   int `gorm:"column:product_id;not null" json:"product_id"`
	Quantity    int `gorm:"column:quantity;not null" json:"quantity"`
}

// TableName overrides default table name
func (OrderItem) TableName() string {
	return "order_items"
}

// CalculateTotalItems calculates total items in order
func (o *Order) CalculateTotalItems() int {
	total := 0
	for _, item := range o.OrderItems {
		total += item.Quantity
	}
	return total
}

// Custom errors
var (
	ErrOrderNotFound      = &OrderError{Message: "order not found"}
	ErrInsufficientStock  = &OrderError{Message: "insufficient stock"}
	ErrUnauthorizedAccess = &OrderError{Message: "unauthorized access to order"}
)

type OrderError struct {
	Message string
}

func (e *OrderError) Error() string {
	return e.Message
}

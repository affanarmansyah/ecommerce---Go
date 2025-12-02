package order

import "time"

// CreateOrderRequest represents create order request
type CreateOrderRequest struct {
	Items []OrderItemRequest `json:"items" binding:"required,min=1,dive"`
}

// OrderItemRequest represents order item in request
type OrderItemRequest struct {
	ProductID int `json:"product_id" binding:"required"`
	Quantity  int `json:"quantity" binding:"required,min=1"`
}

// OrderResponse represents order data in response
type OrderResponse struct {
	OrderID      int                 `json:"order_id"`
	OrderCode    string              `json:"order_code"`
	CustomerID   int                 `json:"customer_id"`
	CustomerName string              `json:"customer_name"`
	TotalItems   int                 `json:"total_items"`
	Items        []OrderItemResponse `json:"items"`
	CreatedAt    time.Time           `json:"created_at"`
	UpdatedAt    time.Time           `json:"updated_at"`
}

// OrderItemResponse represents order item in response
type OrderItemResponse struct {
	OrderItemID int    `json:"order_item_id"`
	ProductID   int    `json:"product_id"`
	ProductCode string `json:"product_code"`
	ProductName string `json:"product_name"`
	Quantity    int    `json:"quantity"`
}

// OrderFilterRequest represents order filter request
type OrderFilterRequest struct {
	StartDate   string `form:"start_date"` // Format: 2006-01-02
	EndDate     string `form:"end_date"`   // Format: 2006-01-02
	ProductCode string `form:"product_code"`
	CustomerID  int    `form:"customer_id"`
	Keyword     string `form:"keyword"`
	Page        int    `form:"page"`
	PageSize    int    `form:"page_size"`
}

// ExportFormat represents export format type
type ExportFormat string

const (
	ExportFormatExcel ExportFormat = "excel"
	ExportFormatCSV   ExportFormat = "csv"
	ExportFormatPDF   ExportFormat = "pdf"
)

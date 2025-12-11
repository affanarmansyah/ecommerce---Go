package order_test

import (
	"testing"

	"go-api/internal/domain/order"

	"github.com/stretchr/testify/assert"
)

// Test 1: CalculateTotalItems
func TestOrder_CalculateTotalItems(t *testing.T) {
	tests := []struct {
		name          string
		order         order.Order
		expectedTotal int
	}{
		{
			name: "single item with quantity 1",
			order: order.Order{
				OrderID:    1,
				CustomerID: 100,
				OrderCode:  "ORD001",
				OrderItems: []order.OrderItem{
					{OrderItemID: 1, OrderID: 1, ProductID: 1, Quantity: 1},
				},
			},
			expectedTotal: 1,
		},
		{
			name: "single item with quantity 5",
			order: order.Order{
				OrderID:    2,
				CustomerID: 100,
				OrderCode:  "ORD002",
				OrderItems: []order.OrderItem{
					{OrderItemID: 1, OrderID: 2, ProductID: 1, Quantity: 5},
				},
			},
			expectedTotal: 5,
		},
		{
			name: "multiple items",
			order: order.Order{
				OrderID:    3,
				CustomerID: 100,
				OrderCode:  "ORD003",
				OrderItems: []order.OrderItem{
					{OrderItemID: 1, OrderID: 3, ProductID: 1, Quantity: 2},
					{OrderItemID: 2, OrderID: 3, ProductID: 2, Quantity: 3},
					{OrderItemID: 3, OrderID: 3, ProductID: 3, Quantity: 1},
				},
			},
			expectedTotal: 6, // 2 + 3 + 1
		},
		{
			name: "empty order items",
			order: order.Order{
				OrderID:    4,
				CustomerID: 100,
				OrderCode:  "ORD004",
				OrderItems: []order.OrderItem{},
			},
			expectedTotal: 0,
		},
		{
			name: "nil order items",
			order: order.Order{
				OrderID:    5,
				CustomerID: 100,
				OrderCode:  "ORD005",
				OrderItems: nil,
			},
			expectedTotal: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			total := tt.order.CalculateTotalItems()
			assert.Equal(t, tt.expectedTotal, total, "CalculateTotalItems should return correct total")
		})
	}
}

// Test 2: TableName for Order
func TestOrder_TableName(t *testing.T) {
	o := order.Order{}
	tableName := o.TableName()

	assert.Equal(t, "orders", tableName, "Order TableName should return 'orders'")
}

// Test 3: TableName for OrderItem
func TestOrderItem_TableName(t *testing.T) {
	oi := order.OrderItem{}
	tableName := oi.TableName()

	assert.Equal(t, "order_items", tableName, "OrderItem TableName should return 'order_items'")
}

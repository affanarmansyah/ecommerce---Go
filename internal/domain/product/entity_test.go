package product_test

import (
	"testing"

	"go-api/internal/domain/product"

	"github.com/stretchr/testify/assert"
)

// Test 1: IsAvailable
func TestProduct_IsAvailable(t *testing.T) {
	tests := []struct {
		name     string
		product  product.Product
		expected bool
	}{
		{
			name: "product with stock available",
			product: product.Product{
				ProductID:   1,
				ProductCode: "P001",
				Name:        "Laptop",
				Stock:       10,
			},
			expected: true,
		},
		{
			name: "product with zero stock",
			product: product.Product{
				ProductID:   2,
				ProductCode: "P002",
				Name:        "Mouse",
				Stock:       0,
			},
			expected: false,
		},
		{
			name: "product with negative stock",
			product: product.Product{
				ProductID:   3,
				ProductCode: "P003",
				Name:        "Keyboard",
				Stock:       -5,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.product.IsAvailable()
			assert.Equal(t, tt.expected, result, "IsAvailable() should return correct value")
		})
	}
}

// Test 2: ReduceStock - Success Cases
func TestProduct_ReduceStock_Success(t *testing.T) {
	tests := []struct {
		name          string
		initialStock  int
		reduceBy      int
		expectedStock int
	}{
		{
			name:          "reduce stock by half",
			initialStock:  10,
			reduceBy:      5,
			expectedStock: 5,
		},
		{
			name:          "reduce stock to zero",
			initialStock:  3,
			reduceBy:      3,
			expectedStock: 0,
		},
		{
			name:          "reduce stock by one",
			initialStock:  100,
			reduceBy:      1,
			expectedStock: 99,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := product.Product{
				ProductID:   1,
				ProductCode: "P001",
				Name:        "Test Product",
				Stock:       tt.initialStock,
			}

			err := p.ReduceStock(tt.reduceBy)

			assert.NoError(t, err, "ReduceStock should not return error")
			assert.Equal(t, tt.expectedStock, p.Stock, "Stock should be reduced correctly")
		})
	}
}

// Test 3: ReduceStock - Error Cases
func TestProduct_ReduceStock_InsufficientStock(t *testing.T) {
	tests := []struct {
		name         string
		initialStock int
		reduceBy     int
	}{
		{
			name:         "reduce more than available",
			initialStock: 5,
			reduceBy:     10,
		},
		{
			name:         "reduce from zero stock",
			initialStock: 0,
			reduceBy:     1,
		},
		{
			name:         "reduce large quantity",
			initialStock: 1,
			reduceBy:     100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := product.Product{
				ProductID:   1,
				ProductCode: "P001",
				Name:        "Test Product",
				Stock:       tt.initialStock,
			}

			err := p.ReduceStock(tt.reduceBy)

			assert.Error(t, err, "ReduceStock should return error")
			assert.Equal(t, product.ErrInsufficientStock, err, "Error should be ErrInsufficientStock")
			assert.Equal(t, tt.initialStock, p.Stock, "Stock should not change when error occurs")
		})
	}
}

// Test 4: AddStock
func TestProduct_AddStock(t *testing.T) {
	tests := []struct {
		name          string
		initialStock  int
		addQuantity   int
		expectedStock int
	}{
		{
			name:          "add stock to existing",
			initialStock:  10,
			addQuantity:   5,
			expectedStock: 15,
		},
		{
			name:          "add stock to zero",
			initialStock:  0,
			addQuantity:   20,
			expectedStock: 20,
		},
		{
			name:          "add large quantity",
			initialStock:  100,
			addQuantity:   1000,
			expectedStock: 1100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := product.Product{
				ProductID:   1,
				ProductCode: "P001",
				Name:        "Test Product",
				Stock:       tt.initialStock,
			}

			p.AddStock(tt.addQuantity)

			assert.Equal(t, tt.expectedStock, p.Stock, "Stock should be increased correctly")
		})
	}
}

// Test 5: TableName
func TestProduct_TableName(t *testing.T) {
	p := product.Product{}
	tableName := p.TableName()

	assert.Equal(t, "products", tableName, "TableName should return 'products'")
}

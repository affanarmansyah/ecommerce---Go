package product

// Tujuan: Define kontrak operasi database
import (
	"context"
	"time"
)

type FilterParams struct {
	StartDate   *time.Time
	EndDate     *time.Time
	ProductCode string
	Keyword     string
	Page        int
	PageSize    int
}

type Repository interface {
	Create(ctx context.Context, product *Product) error

	GetByID(ctx context.Context, productId int) (*Product, error)

	GetByCode(ctx context.Context, code string) (*Product, error)

	GetAll(ctx context.Context, filter FilterParams) ([]Product, int64, error)

	Update(ctx context.Context, product *Product) error

	Delete(ctx context.Context, productId int) error

	ExistsByCode(ctx context.Context, code string) (bool, error)

	ExistsByCodeExcludingID(ctx context.Context, code string, productID int) (bool, error)
}

package user

import (
	"context"
)

// Repository defines user repository interface
type Repository interface {
	// Create creates a new user
	Create(ctx context.Context, user *User) error

	// GetByID retrieves user by ID
	GetByID(ctx context.Context, userID int) (*User, error)

	// GetByEmail retrieves user by email
	GetByEmail(ctx context.Context, email string) (*User, error)

	// GetByEmailWithRole retrieves user by email with role preloaded
	GetByEmailWithRole(ctx context.Context, email string) (*User, error)

	// Update updates user data
	Update(ctx context.Context, user *User) error

	// Delete deletes user by ID
	Delete(ctx context.Context, userID int) error

	// ExistsByEmail checks if email already exists
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}

// TokenRepository defines token storage interface (Redis)
type TokenRepository interface {
	// StoreToken stores JWT token in Redis with expiration
	StoreToken(ctx context.Context, userID int, token string, expiration int64) error

	// GetToken retrieves token from Redis
	GetToken(ctx context.Context, userID int) (string, error)

	// DeleteToken removes token from Redis (logout)
	DeleteToken(ctx context.Context, userID int) error

	// IsTokenBlacklisted checks if token is blacklisted
	IsTokenBlacklisted(ctx context.Context, token string) (bool, error)

	// BlacklistToken adds token to blacklist
	BlacklistToken(ctx context.Context, token string, expiration int64) error
}

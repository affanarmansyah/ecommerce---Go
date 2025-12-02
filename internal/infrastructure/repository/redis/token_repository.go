package redis

import (
	"context"
	"fmt"
	"time"

	"go-api/internal/domain/user"

	"github.com/redis/go-redis/v9"
)

type tokenRepository struct {
	client *redis.Client
}

// NewTokenRepository creates new token repository
func NewTokenRepository(client *redis.Client) user.TokenRepository {
	return &tokenRepository{client: client}
}

// StoreToken stores JWT token in Redis with expiration
func (r *tokenRepository) StoreToken(ctx context.Context, userID int, token string, expiration int64) error {
	key := fmt.Sprintf("jwt:token:%d", userID)
	duration := time.Duration(expiration) * time.Second

	if err := r.client.Set(ctx, key, token, duration).Err(); err != nil {
		return fmt.Errorf("failed to store token: %w", err)
	}
	return nil
}

// GetToken retrieves token from Redis
func (r *tokenRepository) GetToken(ctx context.Context, userID int) (string, error) {
	key := fmt.Sprintf("jwt:token:%d", userID)
	token, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", fmt.Errorf("token not found")
		}
		return "", fmt.Errorf("failed to get token: %w", err)
	}
	return token, nil
}

// DeleteToken removes token from Redis (logout)
func (r *tokenRepository) DeleteToken(ctx context.Context, userID int) error {
	key := fmt.Sprintf("jwt:token:%d", userID)
	if err := r.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete token: %w", err)
	}
	return nil
}

// IsTokenBlacklisted checks if token is blacklisted
func (r *tokenRepository) IsTokenBlacklisted(ctx context.Context, token string) (bool, error) {
	key := fmt.Sprintf("jwt:blacklist:%s", token)
	exists, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check blacklist: %w", err)
	}
	return exists > 0, nil
}

// BlacklistToken adds token to blacklist
func (r *tokenRepository) BlacklistToken(ctx context.Context, token string, expiration int64) error {
	key := fmt.Sprintf("jwt:blacklist:%s", token)
	duration := time.Duration(expiration) * time.Second

	if err := r.client.Set(ctx, key, "1", duration).Err(); err != nil {
		return fmt.Errorf("failed to blacklist token: %w", err)
	}
	return nil
}
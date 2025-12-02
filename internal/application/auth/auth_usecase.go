package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go-api/internal/domain/user"
	"go-api/internal/infrastructure/security"
)

// AuthUseCase handles authentication business logic
type AuthUseCase struct {
	userRepo  user.Repository
	tokenRepo user.TokenRepository
	jwtSvc    *security.JWTService
}

// NewAuthUseCase creates new auth use case
func NewAuthUseCase(
	userRepo user.Repository,
	tokenRepo user.TokenRepository,
	jwtSvc *security.JWTService,
) *AuthUseCase {
	return &AuthUseCase{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
		jwtSvc:    jwtSvc,
	}
}

// Register creates new user account
func (uc *AuthUseCase) Register(ctx context.Context, req RegisterRequest) (*UserResponse, error) {
	// Validate role
	if req.RoleID != user.RoleAdmin && req.RoleID != user.RoleCustomer {
		return nil, errors.New("invalid role ID")
	}

	// Check if email already exists
	exists, err := uc.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check email: %w", err)
	}
	if exists {
		return nil, errors.New("email already registered")
	}

	// Hash password
	hashedPassword, err := security.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	newUser := &user.User{
		Email:    req.Email,
		Password: hashedPassword,
		RoleID:   req.RoleID,
	}

	if err := uc.userRepo.Create(ctx, newUser); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Get role name
	roleName := user.RoleNameCustomer
	if req.RoleID == user.RoleAdmin {
		roleName = user.RoleNameAdmin
	}

	// Return user response
	return &UserResponse{
		UserID:    newUser.UserID,
		Email:     newUser.Email,
		RoleID:    newUser.RoleID,
		RoleName:  roleName,
		CreatedAt: newUser.CreatedAt,
	}, nil
}

// Login authenticates user and generates JWT token
func (uc *AuthUseCase) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	// Get user by email with role
	u, err := uc.userRepo.GetByEmailWithRole(ctx, req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Verify password
	if !security.CheckPassword(req.Password, u.Password) {
		return nil, errors.New("invalid email or password")
	}

	// Generate JWT token
	token, err := uc.jwtSvc.GenerateToken(u.UserID, u.Email, u.RoleID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Store token in Redis
	expiration := int64(uc.jwtSvc.GetExpiration().Seconds())
	if err := uc.tokenRepo.StoreToken(ctx, u.UserID, token, expiration); err != nil {
		return nil, fmt.Errorf("failed to store token: %w", err)
	}

	// Calculate expiration time
	expiresAt := time.Now().Add(uc.jwtSvc.GetExpiration()).Unix()

	// Return login response
	return &LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User: UserResponse{
			UserID:    u.UserID,
			Email:     u.Email,
			RoleID:    u.RoleID,
			RoleName:  u.Role.Name,
			CreatedAt: u.CreatedAt,
		},
	}, nil
}

// Logout invalidates user token
func (uc *AuthUseCase) Logout(ctx context.Context, userID int, token string) error {
	// Delete token from Redis (whitelist)
	if err := uc.tokenRepo.DeleteToken(ctx, userID); err != nil {
		return fmt.Errorf("failed to delete token: %w", err)
	}

	// Add token to blacklist
	expiration := int64(uc.jwtSvc.GetExpiration().Seconds())
	if err := uc.tokenRepo.BlacklistToken(ctx, token, expiration); err != nil {
		return fmt.Errorf("failed to blacklist token: %w", err)
	}

	return nil
}

// ValidateToken validates JWT token and checks if it's blacklisted
func (uc *AuthUseCase) ValidateToken(ctx context.Context, token string) (*security.JWTClaims, error) {
	// Validate token signature and expiration
	claims, err := uc.jwtSvc.ValidateToken(token)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	// Check if token is blacklisted
	isBlacklisted, err := uc.tokenRepo.IsTokenBlacklisted(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("failed to check blacklist: %w", err)
	}
	if isBlacklisted {
		return nil, errors.New("token has been revoked")
	}

	// Check if token exists in Redis (whitelist)
	storedToken, err := uc.tokenRepo.GetToken(ctx, claims.UserID)
	if err != nil {
		return nil, errors.New("token not found or expired")
	}
	if storedToken != token {
		return nil, errors.New("token mismatch")
	}

	return claims, nil
}

// GetUserByID retrieves user by ID
func (uc *AuthUseCase) GetUserByID(ctx context.Context, userID int) (*UserResponse, error) {
	u, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Get role name
	roleName := user.RoleNameCustomer
	if u.RoleID == user.RoleAdmin {
		roleName = user.RoleNameAdmin
	}

	return &UserResponse{
		UserID:    u.UserID,
		Email:     u.Email,
		RoleID:    u.RoleID,
		RoleName:  roleName,
		CreatedAt: u.CreatedAt,
	}, nil
}

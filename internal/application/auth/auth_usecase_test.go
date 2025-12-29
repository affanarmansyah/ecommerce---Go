package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"go-api/internal/application/auth"
	"go-api/internal/config"
	domainUser "go-api/internal/domain/user"
	"go-api/internal/infrastructure/security"
)

func TestUserUseCase_Register_Success(t *testing.T) {

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := domainUser.NewMockRepository(ctrl)
	mockTokenRepo := domainUser.NewMockTokenRepository(ctrl)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret-key",
		ExpirationHours: 24,
	}
	jwtSvc := security.NewJWTService(jwtCfg)

	usecase := auth.NewAuthUseCase(
		mockUserRepo,
		mockTokenRepo,
		jwtSvc,
	)

	ctx := context.Background()

	req := auth.RegisterRequest{
		Email:    "affan@gmail.com",
		Password: "password123",
		RoleID:   2,
	}

	mockUserRepo.EXPECT().
		ExistsByEmail(ctx, req.Email).
		Return(false, nil).
		Times(1)

	mockUserRepo.EXPECT().
		Create(ctx, gomock.Any()).
		DoAndReturn(func(ctx context.Context, u *domainUser.User) error {
			u.UserID = 1
			u.CreatedAt = time.Now()
			u.UpdatedAt = time.Now()
			return nil
		}).
		Times(1)

	result, err := usecase.Register(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, result.UserID)
	assert.Equal(t, "affan@gmail.com", result.Email)
	assert.Equal(t, 2, result.RoleID)

}

func TestUserUseCase_Register_DuplicateEmail(t *testing.T) {

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := domainUser.NewMockRepository(ctrl)
	mockTokenRepo := domainUser.NewMockTokenRepository(ctrl)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret-key",
		ExpirationHours: 24,
	}
	jwtSvc := security.NewJWTService(jwtCfg)

	usecase := auth.NewAuthUseCase(
		mockUserRepo,
		mockTokenRepo,
		jwtSvc,
	)

	ctx := context.Background()

	req := auth.RegisterRequest{
		Email:    "affan@gmail.com",
		Password: "password123",
		RoleID:   2,
	}

	mockUserRepo.EXPECT().
		ExistsByEmail(ctx, req.Email).
		Return(true, nil).
		Times(1)

	result, err := usecase.Register(ctx, req)

	assert.Error(t, err, "Should return error for duplicate email")
	assert.Nil(t, result, "Result should be nil")
	assert.Contains(t, err.Error(), "email already registered")

}

func TestUserUseCase_Register_DBErrorOnCheck(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := domainUser.NewMockRepository(ctrl)
	mockTokenRepo := domainUser.NewMockTokenRepository(ctrl)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret-key",
		ExpirationHours: 24,
	}
	jwtSvc := security.NewJWTService(jwtCfg)

	usecase := auth.NewAuthUseCase(
		mockUserRepo,
		mockTokenRepo,
		jwtSvc,
	)

	ctx := context.Background()

	req := auth.RegisterRequest{
		Email:    "affan@gmail.com",
		Password: "password123",
		RoleID:   2,
	}
	// Mock: ExistsByCode return error (DB down!)
	dbError := errors.New("database connection timeout")
	mockUserRepo.EXPECT().
		ExistsByEmail(ctx, "affan@gmail.com").
		Return(false, dbError).
		Times(1)

	// Execute
	result, err := usecase.Register(ctx, req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to check email")
}

func TestAuthUseCase_Login_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := domainUser.NewMockRepository(ctrl)
	mockTokenRepo := domainUser.NewMockTokenRepository(ctrl)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret",
		ExpirationHours: 24,
	}
	jwtSvc := security.NewJWTService(jwtCfg)

	usecase := auth.NewAuthUseCase(
		mockUserRepo,
		mockTokenRepo,
		jwtSvc,
	)

	ctx := context.Background()

	password := "password123"
	hashedPassword, _ := security.HashPassword(password)

	req := auth.LoginRequest{
		Email:    "user@test.com",
		Password: password,
	}

	user := &domainUser.User{
		UserID:   1,
		Email:    "user@test.com",
		Password: hashedPassword,
		RoleID:   domainUser.RoleCustomer,
		Role: domainUser.Role{
			Name: domainUser.RoleNameCustomer,
		},
		CreatedAt: time.Now(),
	}

	// Get user
	mockUserRepo.EXPECT().
		GetByEmailWithRole(ctx, req.Email).
		Return(user, nil).
		Times(1)

	// Store token
	mockTokenRepo.EXPECT().
		StoreToken(ctx, user.UserID, gomock.Any(), gomock.Any()).
		Return(nil).
		Times(1)

	// Execute
	result, err := usecase.Login(ctx, req)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotEmpty(t, result.Token)
	assert.Equal(t, user.Email, result.User.Email)
	assert.Equal(t, domainUser.RoleNameCustomer, result.User.RoleName)
}

func TestAuthUseCase_Login_UserNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := domainUser.NewMockRepository(ctrl)
	mockTokenRepo := domainUser.NewMockTokenRepository(ctrl)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret",
		ExpirationHours: 24,
	}
	jwtSvc := security.NewJWTService(jwtCfg)

	usecase := auth.NewAuthUseCase(
		mockUserRepo,
		mockTokenRepo,
		jwtSvc,
	)

	ctx := context.Background()

	req := auth.LoginRequest{
		Email:    "affan@gmail.com",
		Password: "password123",
	}
	mockUserRepo.EXPECT().
		GetByEmailWithRole(ctx, req.Email).
		Return(nil, errors.New("invalid email or password")).
		Times(1)

	// Execute
	result, err := usecase.Login(ctx, req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid email or password")
}

func TestAuthUseCase_Login_WrongPassword(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := domainUser.NewMockRepository(ctrl)
	mockTokenRepo := domainUser.NewMockTokenRepository(ctrl)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret",
		ExpirationHours: 24,
	}
	jwtSvc := security.NewJWTService(jwtCfg)

	usecase := auth.NewAuthUseCase(
		mockUserRepo,
		mockTokenRepo,
		jwtSvc,
	)

	ctx := context.Background()

	// password di DB (hash dari "correct-password")
	hashedPassword, _ := security.HashPassword("correct-password")

	req := auth.LoginRequest{
		Email:    "user@test.com",
		Password: "wrong-password", // ❌ salah
	}

	user := &domainUser.User{
		UserID:   1,
		Email:    "user@test.com",
		Password: hashedPassword,
		RoleID:   domainUser.RoleCustomer,
		Role: domainUser.Role{
			Name: domainUser.RoleNameCustomer,
		},
		CreatedAt: time.Now(),
	}

	mockUserRepo.EXPECT().
		GetByEmailWithRole(ctx, req.Email).
		Return(user, nil).
		Times(1)

	// Execute
	result, err := usecase.Login(ctx, req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid email or password")
}

func TestAuthUseCase_Login_FailStoreTokenRedis(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := domainUser.NewMockRepository(ctrl)
	mockTokenRepo := domainUser.NewMockTokenRepository(ctrl)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret",
		ExpirationHours: 24,
	}
	jwtSvc := security.NewJWTService(jwtCfg)

	usecase := auth.NewAuthUseCase(
		mockUserRepo,
		mockTokenRepo,
		jwtSvc,
	)

	ctx := context.Background()

	password := "password123"
	hashedPassword, _ := security.HashPassword(password)

	req := auth.LoginRequest{
		Email:    "user@test.com",
		Password: password,
	}

	user := &domainUser.User{
		UserID:   1,
		Email:    "user@test.com",
		Password: hashedPassword,
		RoleID:   domainUser.RoleCustomer,
		Role: domainUser.Role{
			Name: domainUser.RoleNameCustomer,
		},
		CreatedAt: time.Now(),
	}

	// Get user
	mockUserRepo.EXPECT().
		GetByEmailWithRole(ctx, req.Email).
		Return(user, nil).
		Times(1)

	// Generate token
	mockTokenRepo.EXPECT().
		StoreToken(ctx, user.UserID, gomock.Any(), gomock.Any()).
		Return(errors.New("failed to store token")).
		Times(1)

	// Execute
	result, err := usecase.Login(ctx, req)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to store token")
}

func TestAuthUseCase_Logout_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := domainUser.NewMockRepository(ctrl)

	mockTokenRepo := domainUser.NewMockTokenRepository(ctrl)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret",
		ExpirationHours: 24,
	}
	jwtSvc := security.NewJWTService(jwtCfg)

	usecase := auth.NewAuthUseCase(
		mockUserRepo,
		mockTokenRepo,
		jwtSvc,
	)

	ctx := context.Background()
	userID := 1
	token := "test-token"

	mockTokenRepo.EXPECT().
		DeleteToken(ctx, userID).
		Return(nil).
		Times(1)

	mockTokenRepo.EXPECT().
		BlacklistToken(ctx, token, gomock.Any()).
		Return(nil).
		Times(1)

	// Execute
	err := usecase.Logout(ctx, userID, token)

	// Assert
	assert.NoError(t, err)
}

func TestAuthUseCase_ValidateToken_TokenBlacklisted(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := domainUser.NewMockRepository(ctrl)

	mockTokenRepo := domainUser.NewMockTokenRepository(ctrl)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret",
		ExpirationHours: 24,
	}
	jwtSvc := security.NewJWTService(jwtCfg)

	usecase := auth.NewAuthUseCase(
		mockUserRepo,
		mockTokenRepo,
		jwtSvc,
	)

	ctx := context.Background()

	userID := 1
	email := "affan@gmail.com"
	roleID := domainUser.RoleCustomer

	token, _ := jwtSvc.GenerateToken(userID, email, roleID)

	mockTokenRepo.EXPECT().
		IsTokenBlacklisted(ctx, token).
		Return(true, nil).
		Times(1)

	// Execute
	isBlacklisted, err := usecase.ValidateToken(ctx, token)

	assert.Error(t, err)
	assert.Nil(t, isBlacklisted)
	assert.Contains(t, err.Error(), "token has been revoked")
}

func TestAuthUseCase_ValidateToken_TokenNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := domainUser.NewMockRepository(ctrl)

	mockTokenRepo := domainUser.NewMockTokenRepository(ctrl)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret",
		ExpirationHours: 24,
	}
	jwtSvc := security.NewJWTService(jwtCfg)

	usecase := auth.NewAuthUseCase(
		mockUserRepo,
		mockTokenRepo,
		jwtSvc,
	)

	ctx := context.Background()

	userID := 1
	email := "affan@gmail.com"
	roleID := domainUser.RoleCustomer

	token, _ := jwtSvc.GenerateToken(userID, email, roleID)

	mockTokenRepo.EXPECT().
		IsTokenBlacklisted(ctx, token).
		Return(false, errors.New("token not found")).
		Times(1)

	// Execute
	isBlacklisted, err := usecase.ValidateToken(ctx, token)

	assert.Error(t, err)
	assert.Nil(t, isBlacklisted)
	assert.Contains(t, err.Error(), "failed to check blacklist")

}

func TestAuthUseCase_ValidateToken_TokenMismatch(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := domainUser.NewMockRepository(ctrl)

	mockTokenRepo := domainUser.NewMockTokenRepository(ctrl)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret",
		ExpirationHours: 24,
	}
	jwtSvc := security.NewJWTService(jwtCfg)

	usecase := auth.NewAuthUseCase(
		mockUserRepo,
		mockTokenRepo,
		jwtSvc,
	)

	ctx := context.Background()

	userID := 1
	email := "test@gmail.com"
	roleID := domainUser.RoleCustomer

	token, _ := jwtSvc.GenerateToken(userID, email, roleID)

	mockTokenRepo.EXPECT().
		IsTokenBlacklisted(ctx, token).
		Return(false, nil).
		Times(1)

	mockTokenRepo.EXPECT().
		GetToken(ctx, userID).
		Return("mismath", nil).
		Times(1)

	// Execute
	_, err := usecase.ValidateToken(ctx, token)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "token mismatch")
}

func TestAuthUseCase_ValidateToken_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := domainUser.NewMockRepository(ctrl)

	mockTokenRepo := domainUser.NewMockTokenRepository(ctrl)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret",
		ExpirationHours: 24,
	}
	jwtSvc := security.NewJWTService(jwtCfg)

	usecase := auth.NewAuthUseCase(
		mockUserRepo,
		mockTokenRepo,
		jwtSvc,
	)

	ctx := context.Background()

	userID := 1
	email := "test@gmail.com"
	roleID := domainUser.RoleAdmin

	token, _ := jwtSvc.GenerateToken(userID, email, roleID)

	mockTokenRepo.EXPECT().
		IsTokenBlacklisted(ctx, token).
		Return(false, nil).
		Times(1)

	mockTokenRepo.EXPECT().
		GetToken(ctx, userID).
		Return(token, nil).
		Times(1)

	// Execute
	result, err := usecase.ValidateToken(ctx, token)

	assert.NoError(t, err)
	assert.NotNil(t, result)
}

func TestAuthUseCase_GetUserByID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := domainUser.NewMockRepository(ctrl)

	mockTokenRepo := domainUser.NewMockTokenRepository(ctrl)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret",
		ExpirationHours: 24,
	}
	jwtSvc := security.NewJWTService(jwtCfg)

	usecase := auth.NewAuthUseCase(
		mockUserRepo,
		mockTokenRepo,
		jwtSvc,
	)

	ctx := context.Background()
	userID := 1

	mockUserRepo.EXPECT().
		GetByID(ctx, userID).
		Return(nil, errors.New("user not found")).
		Times(1)

	result, err := usecase.GetUserByID(ctx, userID)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "user not found")
}

func TestAuthUseCase_GetUserByID_Success_Customer(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := domainUser.NewMockRepository(ctrl)
	mockTokenRepo := domainUser.NewMockTokenRepository(ctrl)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret",
		ExpirationHours: 24,
	}
	jwtSvc := security.NewJWTService(jwtCfg)

	usecase := auth.NewAuthUseCase(
		mockUserRepo,
		mockTokenRepo,
		jwtSvc,
	)

	ctx := context.Background()

	userID := 2
	user := &domainUser.User{
		UserID: userID,
		RoleID: domainUser.RoleCustomer,
	}

	mockUserRepo.EXPECT().
		GetByID(ctx, userID).
		Return(user, nil).
		Times(1)

	result, err := usecase.GetUserByID(ctx, userID)

	assert.NoError(t, err)
	assert.NotNil(t, userID, result.UserID)
	assert.Equal(t, domainUser.RoleCustomer, result.RoleID)
	assert.Equal(t, domainUser.RoleNameCustomer, result.RoleName)
}

func TestAuthUseCase_GetUserByID_Success_Admin(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := domainUser.NewMockRepository(ctrl)
	mockTokenRepo := domainUser.NewMockTokenRepository(ctrl)

	jwtCfg := &config.JWTConfig{
		Secret:          "test-secret",
		ExpirationHours: 24,
	}
	jwtSvc := security.NewJWTService(jwtCfg)

	usecase := auth.NewAuthUseCase(
		mockUserRepo,
		mockTokenRepo,
		jwtSvc,
	)

	ctx := context.Background()

	userID := 1
	user := &domainUser.User{
		UserID: userID,
		RoleID: domainUser.RoleAdmin,
	}

	mockUserRepo.EXPECT().
		GetByID(ctx, userID).
		Return(user, nil).
		Times(1)

	result, err := usecase.GetUserByID(ctx, userID)

	assert.NoError(t, err)
	assert.NotNil(t, userID, result.UserID)
	assert.Equal(t, domainUser.RoleAdmin, result.RoleID)
	assert.Equal(t, domainUser.RoleNameAdmin, result.RoleName)
}

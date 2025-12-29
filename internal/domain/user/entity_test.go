package user_test

import (
	"testing"

	"go-api/internal/domain/user"

	"github.com/stretchr/testify/assert"
)

// Test 1: IsAdmin
func TestUser_IsAdmin(t *testing.T) {
	tests := []struct {
		name     string
		user     user.User
		expected bool
	}{
		{
			name: "user with admin role",
			user: user.User{
				UserID:   1,
				Email:    "admin@example.com",
				Password: "hashedpassword",
				RoleID:   user.RoleAdmin, // 1
			},
			expected: true,
		},
		{
			name: "user with customer role",
			user: user.User{
				UserID:   2,
				Email:    "customer@example.com",
				Password: "hashedpassword",
				RoleID:   user.RoleCustomer, // 2
			},
			expected: false,
		},
		{
			name: "user with invalid role",
			user: user.User{
				UserID:   3,
				Email:    "user@example.com",
				Password: "hashedpassword",
				RoleID:   999,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.user.IsAdmin()
			assert.Equal(t, tt.expected, result, "IsAdmin should return correct value")
		})
	}
}

// Test 2: IsCustomer
func TestUser_IsCustomer(t *testing.T) {
	tests := []struct {
		name     string
		user     user.User
		expected bool
	}{
		{
			name: "user with customer role",
			user: user.User{
				UserID:   1,
				Email:    "customer@example.com",
				Password: "hashedpassword",
				RoleID:   user.RoleCustomer, // 2
			},
			expected: true,
		},
		{
			name: "user with admin role",
			user: user.User{
				UserID:   2,
				Email:    "admin@example.com",
				Password: "hashedpassword",
				RoleID:   user.RoleAdmin, // 1
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.user.IsCustomer()
			assert.Equal(t, tt.expected, result, "IsCustomer should return correct value")
		})
	}
}

// Test 3: Role.IsAdmin
func TestRole_IsAdmin(t *testing.T) {
	tests := []struct {
		name     string
		role     user.Role
		expected bool
	}{
		{
			name: "admin role",
			role: user.Role{
				RoleID: 1,
				Name:   user.RoleNameAdmin,
			},
			expected: true,
		},
		{
			name: "customer role",
			role: user.Role{
				RoleID: 2,
				Name:   user.RoleNameCustomer,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.role.IsAdmin()
			assert.Equal(t, tt.expected, result, "Role.IsAdmin should return correct value")
		})
	}
}

// Test 4: Role.IsCustomer
func TestRole_IsCustomer(t *testing.T) {
	tests := []struct {
		name     string
		role     user.Role
		expected bool
	}{
		{
			name: "customer role",
			role: user.Role{
				RoleID: 2,
				Name:   user.RoleNameCustomer,
			},
			expected: true,
		},
		{
			name: "admin role",
			role: user.Role{
				RoleID: 1,
				Name:   user.RoleNameAdmin,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.role.IsCustomer()
			assert.Equal(t, tt.expected, result, "Role.IsCustomer should return correct value")
		})
	}
}

// Test 5: TableName for User
func TestUser_TableName(t *testing.T) {
	u := user.User{}
	tableName := u.TableName()

	assert.Equal(t, "users", tableName, "User TableName should return 'users'")
}

// Test 6: TableName for Role
func TestRole_TableName(t *testing.T) {
	r := user.Role{}
	tableName := r.TableName()

	assert.Equal(t, "roles", tableName, "Role TableName should return 'roles'")
}

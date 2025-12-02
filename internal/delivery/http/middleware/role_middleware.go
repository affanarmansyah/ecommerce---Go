package middleware

import (
	"go-api/internal/domain/user"
	"go-api/pkg/response"

	"github.com/gin-gonic/gin"
)

// RequireRole checks if user has required role
func RequireRole(allowedRoles ...int) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get role from context (set by auth middleware)
		roleID, exists := c.Get("role_id")
		if !exists {
			response.Unauthorized(c, "User not authenticated")
			c.Abort()
			return
		}

		// Check if user role is in allowed roles
		userRole := roleID.(int)
		allowed := false
		for _, role := range allowedRoles {
			if userRole == role {
				allowed = true
				break
			}
		}

		if !allowed {
			response.Forbidden(c, "Access denied. Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAdmin checks if user is admin
func RequireAdmin() gin.HandlerFunc {
	return RequireRole(user.RoleAdmin)
}

// RequireCustomer checks if user is customer
func RequireCustomer() gin.HandlerFunc {
	return RequireRole(user.RoleCustomer)
}

// RequireAdminOrCustomer allows both admin and customer
func RequireAdminOrCustomer() gin.HandlerFunc {
	return RequireRole(user.RoleAdmin, user.RoleCustomer)
}
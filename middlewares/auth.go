package middlewares

import (
	"net/http"
	"strconv"
	"strings"

	"site/utils"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware validates a JWT from the `Authorization: Bearer <token>` header
// or from the `?token=` query param. It places the following keys into Gin context:
//   - "user_id"  (uint)
//   - "userRole" (string)  // original role value from token
//   - "role"     (string)  // same as userRole (for consistency)
//   - "is_admin" (bool)
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenString string

		// Prefer Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			parts := strings.Fields(authHeader)
			if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
				tokenString = parts[1]
			}
		}

		// Fallback to query param
		if tokenString == "" {
			tokenString = c.Query("token")
		}

		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization token missing"})
			c.Abort()
			return
		}

		claims, err := utils.ValidateToken(tokenString)
		if err != nil || claims == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// user_id - handle number or string
		if v, ok := claims["user_id"]; ok {
			switch t := v.(type) {
			case float64:
				c.Set("user_id", uint(t))
			case int:
				c.Set("user_id", uint(t))
			case int64:
				c.Set("user_id", uint(t))
			case uint:
				c.Set("user_id", t)
			case string:
				if n, err := strconv.ParseUint(t, 10, 64); err == nil {
					c.Set("user_id", uint(n))
				} else {
					// keep raw value if parse fails
					c.Set("user_id", t)
				}
			default:
				c.Set("user_id", t)
			}
		}

		// role - ensure string and lowercase check for admin
		role := ""
		if r, ok := claims["role"].(string); ok {
			role = r
		} else if r2, ok := claims["userRole"].(string); ok { // fallback name
			role = r2
		}

		c.Set("userRole", role)
		c.Set("role", role)
		c.Set("is_admin", strings.ToLower(role) == "admin")

		c.Next()
	}
}

// AdminMiddleware ensures the current request belongs to an admin user.
// Use this for admin-only routes.
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, exists := c.Get("userRole")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden: Admin access only"})
			c.Abort()
			return
		}
		roleStr, _ := roleVal.(string)
		if strings.ToLower(roleStr) != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden: Admin access only"})
			c.Abort()
			return
		}
		c.Next()
	}
}

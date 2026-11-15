package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/config"
)

// CORS middleware handles Cross-Origin Resource Sharing
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Tenant-ID, X-Request-ID")
		c.Writer.Header().Set("Access-Control-Expose-Headers", "Content-Length, X-Request-ID")
		c.Writer.Header().Set("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// RequestID middleware adds a unique request ID
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}
		c.Set("request_id", requestID)
		c.Writer.Header().Set("X-Request-ID", requestID)
		c.Next()
	}
}

// Logger middleware logs requests
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Use Gin's default logger
		c.Next()
	}
}

// Recovery middleware recovers from panics
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":   "Internal Server Error",
					"message": "An unexpected error occurred",
				})
				c.Abort()
			}
		}()
		c.Next()
	}
}

// Auth middleware validates authentication
func Auth(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check for API key
		apiKey := c.GetHeader("X-API-Key")
		if apiKey != "" {
			// TODO: Validate API key
			c.Set("auth_type", "api_key")
			c.Set("api_key", apiKey)
			c.Next()
			return
		}

		// Check for Bearer token
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
				token := parts[1]
				// TODO: Validate JWT token
				c.Set("auth_type", "bearer")
				c.Set("token", token)
				c.Next()
				return
			}
		}

		// Check for admin token
		if cfg.AdminToken != "" {
			adminToken := c.GetHeader("X-Admin-Token")
			if adminToken == cfg.AdminToken {
				c.Set("auth_type", "admin")
				c.Next()
				return
			}
		}

		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "Unauthorized",
			"message": "Authentication required",
		})
		c.Abort()
	}
}

// TenantContext middleware extracts tenant context
func TenantContext(tenantSvc interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get tenant ID from header
		tenantID := c.GetHeader("X-Tenant-ID")
		if tenantID != "" {
			c.Set("tenant_id", tenantID)
		}

		// Get tenant from query parameter
		if tenantID == "" {
			tenantID = c.Query("tenant_id")
			if tenantID != "" {
				c.Set("tenant_id", tenantID)
			}
		}

		c.Next()
	}
}

func generateRequestID() string {
	// Generate a simple request ID
	// In production, use UUID or similar
	return "req-" + randomString(16)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[i%len(letters)]
	}
	return string(b)
}

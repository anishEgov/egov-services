package middleware

import (
	"github.com/gin-gonic/gin"
)

// TenantExtractor middleware extracts tenant ID from request
func TenantExtractor() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := c.Query("tenantId")
		if tenantID == "" {
			tenantID = c.GetHeader("X-Tenant-Id")
		}

		if tenantID != "" {
			c.Set("tenantId", tenantID)
		}

		c.Next()
	}
}

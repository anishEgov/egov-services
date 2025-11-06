package routes

import (
	"hrms/internal/config"
	"hrms/internal/handlers"
	"hrms/internal/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes sets up all application routes
func SetupRoutes(router *gin.Engine, employeeHandler *handlers.EmployeeHandler, cfg *config.Config) {
	// Global middleware
	router.Use(middleware.Logger())
	router.Use(middleware.CORS())
	router.Use(middleware.TenantExtractor())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "UP",
			"service": "egov-hrms",
		})
	})

	// API routes
	api := router.Group(cfg.Server.ContextPath)
	{
		// Employee endpoints
		employees := api.Group("/employees")
		{
			employees.POST("/_create", employeeHandler.Create)
			employees.POST("/_update", employeeHandler.Update)
			employees.POST("/_search", employeeHandler.Search)
			employees.POST("/_count", employeeHandler.Count)
		}
	}
}

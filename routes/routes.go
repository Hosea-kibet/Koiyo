package routes

import (
	"real-estate/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	router := gin.Default()

	// Initialize controllers
	propertyController := controllers.NewPropertyController()
	agentController := controllers.NewAgentController()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Real Estate API is running",
			"status":  "healthy",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Property routes
		properties := v1.Group("/properties")
		{
			properties.POST("", propertyController.CreateProperty)
			properties.GET("", propertyController.GetProperties)
			properties.GET("/:id", propertyController.GetProperty)
			properties.PUT("/:id", propertyController.UpdateProperty)
			properties.DELETE("/:id", propertyController.DeleteProperty)
		}

		// Agent routes
		agents := v1.Group("/agents")
		{
			agents.POST("", agentController.CreateAgent)
			agents.GET("", agentController.GetAgents)
			agents.GET("/:id", agentController.GetAgent)
			agents.GET("/:id/properties", propertyController.GetPropertiesByAgent)
		}

		// Additional property routes
		properties.PATCH("/:id/status", propertyController.UpdatePropertyStatus)
	}

	return router
}

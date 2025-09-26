package controllers

import (
	"fmt"
	"net/http"
	"real-estate/models"
	"real-estate/services"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PropertyController struct {
	propertyService *services.PropertyService
}

// NewPropertyController creates a new property controller instance
func NewPropertyController() *PropertyController {
	return &PropertyController{
		propertyService: services.NewPropertyService(),
	}
}

// CreateProperty handles POST /properties
func (pc *PropertyController) CreateProperty(c *gin.Context) {
	var property models.Property

	// Bind JSON request to property struct
	if err := c.ShouldBindJSON(&property); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Create property using service
	if err := pc.propertyService.CreateProperty(&property); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to create property",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "Property created successfully",
		"property": property,
	})
}

// GetProperties handles GET /properties
func (pc *PropertyController) GetProperties(c *gin.Context) {
	// Build filter from query parameters
	filter := services.PropertyFilter{
		Status:       c.Query("status"),
		PropertyType: c.Query("type"),
	}

	// Parse price filters
	if minPrice := c.Query("min_price"); minPrice != "" {
		if price, err := strconv.ParseFloat(minPrice, 64); err == nil {
			filter.MinPrice = price
		}
	}
	if maxPrice := c.Query("max_price"); maxPrice != "" {
		if price, err := strconv.ParseFloat(maxPrice, 64); err == nil {
			filter.MaxPrice = price
		}
	}

	// Get properties using service
	properties, err := pc.propertyService.GetProperties(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch properties",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "Properties retrieved successfully",
		"properties": properties,
		"count":      len(properties),
	})
}

// GetProperty handles GET /properties/:id
func (pc *PropertyController) GetProperty(c *gin.Context) {
	id := c.Param("id")

	// Get property using service
	property, err := pc.propertyService.GetPropertyByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Property not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Property retrieved successfully",
		"property": property,
	})
}

// UpdateProperty handles PUT /properties/:id
func (pc *PropertyController) UpdateProperty(c *gin.Context) {
	id := c.Param("id")

	var updateData models.Property
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Update property using service
	property, err := pc.propertyService.UpdateProperty(id, &updateData)
	if err != nil {
		if err.Error() == "property not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Property not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to update property",
				"details": err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Property updated successfully",
		"property": property,
	})
}

// DeleteProperty handles DELETE /properties/:id
func (pc *PropertyController) DeleteProperty(c *gin.Context) {
	id := c.Param("id")

	// Delete property using service
	if err := pc.propertyService.DeleteProperty(id); err != nil {
		if err.Error() == "property not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Property not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to delete property",
				"details": err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Property deleted successfully",
	})
}

// GetPropertiesByAgent handles GET /agents/:id/properties
func (pc *PropertyController) GetPropertiesByAgent(c *gin.Context) {
	agentIDStr := c.Param("id")

	// Convert string to uint
	var agentID uint
	if _, err := fmt.Sscanf(agentIDStr, "%d", &agentID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid agent ID",
		})
		return
	}

	// Get properties using service
	properties, err := pc.propertyService.GetPropertiesByAgentID(agentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch properties",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "Properties retrieved successfully",
		"properties": properties,
		"count":      len(properties),
	})
}

// UpdatePropertyStatus handles PATCH /properties/:id/status
func (pc *PropertyController) UpdatePropertyStatus(c *gin.Context) {
	id := c.Param("id")

	var statusUpdate struct {
		Status string `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&statusUpdate); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Update property status using service
	if err := pc.propertyService.UpdatePropertyStatus(id, statusUpdate.Status); err != nil {
		if err.Error() == "property not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Property not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to update property status",
				"details": err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Property status updated successfully",
	})
}

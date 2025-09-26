package services

import (
	"errors"
	"real-estate/config"
	"real-estate/models"
)

type PropertyService struct{}

type PropertyFilter struct {
	Status       string
	PropertyType string
	MinPrice     float64
	MaxPrice     float64
}

// NewPropertyService creates a new property service instance
func NewPropertyService() *PropertyService {
	return &PropertyService{}
}

// CreateProperty creates a new property
func (ps *PropertyService) CreateProperty(property *models.Property) error {
	// Validate required fields
	if property.Title == "" || property.Price <= 0 || property.Location == "" || property.PropertyType == "" {
		return errors.New("title, price, location, and property type are required")
	}

	// Create property in database
	if err := config.DB.Create(property).Error; err != nil {
		return err
	}

	// Load agent information if agent_id is provided
	if property.AgentID > 0 {
		config.DB.Preload("Agent").First(property, property.ID)
	}

	return nil
}

// GetProperties retrieves properties with optional filtering
func (ps *PropertyService) GetProperties(filter PropertyFilter) ([]models.Property, error) {
	var properties []models.Property

	query := config.DB.Preload("Agent")

	// Apply filters
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.PropertyType != "" {
		query = query.Where("property_type = ?", filter.PropertyType)
	}
	if filter.MinPrice > 0 {
		query = query.Where("price >= ?", filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		query = query.Where("price <= ?", filter.MaxPrice)
	}

	if err := query.Find(&properties).Error; err != nil {
		return nil, err
	}

	return properties, nil
}

// GetPropertyByID retrieves a property by its ID
func (ps *PropertyService) GetPropertyByID(id string) (*models.Property, error) {
	var property models.Property

	if err := config.DB.Preload("Agent").First(&property, id).Error; err != nil {
		return nil, errors.New("property not found")
	}

	return &property, nil
}

// UpdateProperty updates an existing property
func (ps *PropertyService) UpdateProperty(id string, updateData *models.Property) (*models.Property, error) {
	var property models.Property

	// Check if property exists
	if err := config.DB.First(&property, id).Error; err != nil {
		return nil, errors.New("property not found")
	}

	// Update property
	if err := config.DB.Model(&property).Updates(updateData).Error; err != nil {
		return nil, err
	}

	// Reload with agent information
	config.DB.Preload("Agent").First(&property, id)

	return &property, nil
}

// DeleteProperty deletes a property by ID
func (ps *PropertyService) DeleteProperty(id string) error {
	var property models.Property

	if err := config.DB.First(&property, id).Error; err != nil {
		return errors.New("property not found")
	}

	if err := config.DB.Delete(&property).Error; err != nil {
		return err
	}

	return nil
}

// GetPropertiesByAgentID retrieves all properties for a specific agent
func (ps *PropertyService) GetPropertiesByAgentID(agentID uint) ([]models.Property, error) {
	var properties []models.Property

	if err := config.DB.Preload("Agent").Where("agent_id = ?", agentID).Find(&properties).Error; err != nil {
		return nil, err
	}

	return properties, nil
}

// UpdatePropertyStatus updates only the status of a property
func (ps *PropertyService) UpdatePropertyStatus(id string, status string) error {
	var property models.Property

	if err := config.DB.First(&property, id).Error; err != nil {
		return errors.New("property not found")
	}

	if err := config.DB.Model(&property).Update("status", status).Error; err != nil {
		return err
	}

	return nil
}

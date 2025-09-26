package services

import (
	"errors"
	"real-estate/config"
	"real-estate/models"
)

type AgentService struct{}

// NewAgentService creates a new agent service instance
func NewAgentService() *AgentService {
	return &AgentService{}
}

// CreateAgent creates a new agent
func (as *AgentService) CreateAgent(agent *models.Agent) error {
	// Validate required fields
	if agent.Name == "" || agent.Email == "" {
		return errors.New("name and email are required")
	}

	if err := config.DB.Create(agent).Error; err != nil {
		return err
	}

	return nil
}

// GetAgents retrieves all agents
func (as *AgentService) GetAgents() ([]models.Agent, error) {
	var agents []models.Agent

	if err := config.DB.Find(&agents).Error; err != nil {
		return nil, err
	}

	return agents, nil
}

// GetAgentByID retrieves an agent by ID
func (as *AgentService) GetAgentByID(id string) (*models.Agent, error) {
	var agent models.Agent

	if err := config.DB.First(&agent, id).Error; err != nil {
		return nil, errors.New("agent not found")
	}

	return &agent, nil
}

// UpdateAgent updates an existing agent
func (as *AgentService) UpdateAgent(id string, updateData *models.Agent) (*models.Agent, error) {
	var agent models.Agent

	// Check if agent exists
	if err := config.DB.First(&agent, id).Error; err != nil {
		return nil, errors.New("agent not found")
	}

	// Update agent
	if err := config.DB.Model(&agent).Updates(updateData).Error; err != nil {
		return nil, err
	}

	return &agent, nil
}

// DeleteAgent deletes an agent by ID
func (as *AgentService) DeleteAgent(id string) error {
	var agent models.Agent

	if err := config.DB.First(&agent, id).Error; err != nil {
		return errors.New("agent not found")
	}

	if err := config.DB.Delete(&agent).Error; err != nil {
		return err
	}

	return nil
}

// GetAgentByEmail retrieves an agent by email
func (as *AgentService) GetAgentByEmail(email string) (*models.Agent, error) {
	var agent models.Agent

	if err := config.DB.Where("email = ?", email).First(&agent).Error; err != nil {
		return nil, errors.New("agent not found")
	}

	return &agent, nil
}

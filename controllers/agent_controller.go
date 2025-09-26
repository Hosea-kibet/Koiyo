package controllers

import (
	"net/http"
	"real-estate/models"
	"real-estate/services"

	"github.com/gin-gonic/gin"
)

type AgentController struct {
	agentService *services.AgentService
}

// NewAgentController creates a new agent controller instance
func NewAgentController() *AgentController {
	return &AgentController{
		agentService: services.NewAgentService(),
	}
}

// CreateAgent handles POST /agents
func (ac *AgentController) CreateAgent(c *gin.Context) {
	var agent models.Agent

	if err := c.ShouldBindJSON(&agent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Create agent using service
	if err := ac.agentService.CreateAgent(&agent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to create agent",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Agent created successfully",
		"agent":   agent,
	})
}

// GetAgents handles GET /agents
func (ac *AgentController) GetAgents(c *gin.Context) {
	// Get agents using service
	agents, err := ac.agentService.GetAgents()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch agents",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Agents retrieved successfully",
		"agents":  agents,
		"count":   len(agents),
	})
}

// GetAgent handles GET /agents/:id
func (ac *AgentController) GetAgent(c *gin.Context) {
	id := c.Param("id")

	// Get agent using service
	agent, err := ac.agentService.GetAgentByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Agent not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Agent retrieved successfully",
		"agent":   agent,
	})
}

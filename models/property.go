package models

import (
	"time"

	"gorm.io/gorm"
)

type Property struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	Title        string         `json:"title" gorm:"not null"`
	Description  string         `json:"description"`
	Price        float64        `json:"price" gorm:"not null"`
	Location     string         `json:"location" gorm:"not null"`
	PropertyType string         `json:"property_type" gorm:"not null"` // apartment, house, commercial, etc.
	Bedrooms     int            `json:"bedrooms"`
	Bathrooms    int            `json:"bathrooms"`
	Area         float64        `json:"area"`                              // in square meters or feet
	Status       string         `json:"status" gorm:"default:'available'"` // available, sold, rented
	AgentID      uint           `json:"agent_id"`
	Agent        Agent          `json:"agent,omitempty" gorm:"foreignKey:AgentID"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

type Agent struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"not null"`
	Email     string         `json:"email" gorm:"uniqueIndex;not null"`
	Phone     string         `json:"phone"`
	Company   string         `json:"company"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

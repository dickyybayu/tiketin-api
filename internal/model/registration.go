package model

import (
	"time"

	"gorm.io/gorm"
)

type RegistrationStatus string

const (
	RegistrationStatusActive    RegistrationStatus = "active"
	RegistrationStatusCancelled RegistrationStatus = "cancelled"
)

type Registration struct {
	ID           uint               `gorm:"primaryKey" json:"id"`
	UserID       uint               `gorm:"not null;index" json:"user_id"`
	User         User               `json:"user,omitempty"`
	EventID      uint               `gorm:"not null;index" json:"event_id"`
	Event        Event              `json:"event,omitempty"`
	TicketTypeID uint               `gorm:"not null;index" json:"ticket_type_id"`
	TicketType   TicketType         `json:"ticket_type,omitempty"`
	Status       RegistrationStatus `gorm:"size:20;not null;default:active" json:"status"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
	DeletedAt    gorm.DeletedAt     `gorm:"index" json:"-"`
}

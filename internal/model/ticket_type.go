package model

import (
	"time"

	"gorm.io/gorm"
)

type TicketType struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	EventID       uint           `gorm:"not null;index" json:"event_id"`
	Event         Event          `json:"-"`
	Name          string         `gorm:"size:100;not null" json:"name"`
	Description   string         `gorm:"size:255" json:"description"`
	Price         int64          `gorm:"not null;default:0" json:"price"`
	Quota         int            `gorm:"not null" json:"quota"`
	Sold          int            `gorm:"not null;default:0" json:"sold"`
	SalesStart    time.Time      `json:"sales_start"`
	SalesEnd      time.Time      `json:"sales_end"`
	Registrations []Registration `json:"registrations,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

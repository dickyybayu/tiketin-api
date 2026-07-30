package model

import (
	"fmt"
	"time"

	"github.com/gosimple/slug"
	"gorm.io/gorm"
)

type EventStatus string

const (
	EventStatusDraft     EventStatus = "draft"
	EventStatusPublished EventStatus = "published"
	EventStatusCancelled EventStatus = "cancelled"
	EventStatusCompleted EventStatus = "completed"
)

type Event struct {
	ID          uint        `gorm:"primaryKey" json:"id"`
	Title       string      `gorm:"size:200;not null" json:"title"`
	Slug        string      `gorm:"size:220;uniqueIndex;not null" json:"slug"`
	Description string      `gorm:"type:text" json:"description"`
	Location    string      `gorm:"size:255;not null" json:"location"`
	StartAt     time.Time   `gorm:"not null" json:"start_at"`
	EndAt       time.Time   `gorm:"not null" json:"end_at"`
	Status      EventStatus `gorm:"size:20;not null;default:draft" json:"status"`

	OrganizerID uint `gorm:"not null;index" json:"organizer_id"`
	Organizer   User `gorm:"foreignKey:OrganizerID" json:"organizer,omitempty"`

	CategoryID uint     `gorm:"not null;index" json:"category_id"`
	Category   Category `json:"category,omitempty"`

	TicketTypes   []TicketType   `json:"ticket_types,omitempty"`
	Registrations []Registration `json:"registrations,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (e *Event) BeforeCreate(tx *gorm.DB) error {
	if e.Slug == "" {
		e.Slug = slug.Make(e.Title)
	}

	return nil
}

func (e *Event) BeforeDelete(tx *gorm.DB) error {
	var ticketTypeCount int64

	if err := tx.Model(&TicketType{}).
		Where("event_id = ?", e.ID).
		Count(&ticketTypeCount).Error; err != nil {
		return err
	}

	if ticketTypeCount > 0 {
		return fmt.Errorf("event cannot be deleted because it still has ticket types")
	}

	return nil
}

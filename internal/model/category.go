package model

import (
	"fmt"
	"time"

	"github.com/gosimple/slug"
	"gorm.io/gorm"
)

type Category struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:100;uniqueIndex;not null" json:"name"`
	Slug      string         `gorm:"size:120;uniqueIndex;not null" json:"slug"`
	Events    []Event        `json:"events,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (c *Category) BeforeCreate(tx *gorm.DB) error {
	if c.Slug == "" {
		c.Slug = slug.Make(c.Name)
	}

	return nil
}

func (c *Category) BeforeDelete(tx *gorm.DB) error {
	var eventCount int64

	if err := tx.Model(&Event{}).
		Where("category_id = ?", c.ID).
		Count(&eventCount).Error; err != nil {
		return err
	}

	if eventCount > 0 {
		return fmt.Errorf("category cannot be deleted because it still has active events")
	}

	return nil
}

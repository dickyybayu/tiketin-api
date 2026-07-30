package dto

import "time"

type CreateEventRequest struct {
	Title       string    `json:"title" binding:"required,min=3,max=200"`
	Description string    `json:"description" binding:"required"`
	Location    string    `json:"location" binding:"required,min=3,max=255"`
	StartAt     time.Time `json:"start_at" binding:"required"`
	EndAt       time.Time `json:"end_at" binding:"required"`
	CategoryID  uint      `json:"category_id" binding:"required"`
}

type UpdateEventRequest struct {
	Title       string    `json:"title" binding:"required,min=3,max=200"`
	Description string    `json:"description" binding:"required"`
	Location    string    `json:"location" binding:"required,min=3,max=255"`
	StartAt     time.Time `json:"start_at" binding:"required"`
	EndAt       time.Time `json:"end_at" binding:"required"`
	CategoryID  uint      `json:"category_id" binding:"required"`
}

type EventResponse struct {
	ID          uint             `json:"id"`
	Title       string           `json:"title"`
	Slug        string           `json:"slug"`
	Description string           `json:"description"`
	Location    string           `json:"location"`
	StartAt     time.Time        `json:"start_at"`
	EndAt       time.Time        `json:"end_at"`
	Status      string           `json:"status"`
	Organizer   UserResponse     `json:"organizer"`
	Category    CategoryResponse `json:"category"`
}

type EventQueryRequest struct {
	Search     string `form:"search"`
	Status     string `form:"status"`
	CategoryID uint   `form:"category_id"`
	Sort       string `form:"sort"`
	Order      string `form:"order"`
	Page       int    `form:"page"`
	PageSize   int    `form:"page_size"`
}

type PaginationMeta struct {
	TotalData   int64 `json:"total_data"`
	TotalPage   int   `json:"total_page"`
	CurrentPage int   `json:"current_page"`
	PageSize    int   `json:"page_size"`
}

type EventListResponse struct {
	Events []EventResponse `json:"events"`
	Meta   PaginationMeta  `json:"meta"`
}

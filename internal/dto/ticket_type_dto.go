package dto

import "time"

type CreateTicketTypeRequest struct {
	Name        string    `json:"name" binding:"required,min=3,max=100"`
	Description string    `json:"description" binding:"max=255"`
	Price       int64     `json:"price" binding:"gte=0"`
	Quota       int       `json:"quota" binding:"required,gt=0"`
	SalesStart  time.Time `json:"sales_start" binding:"required"`
	SalesEnd    time.Time `json:"sales_end" binding:"required"`
}

type UpdateTicketTypeRequest struct {
	Name        string    `json:"name" binding:"required,min=3,max=100"`
	Description string    `json:"description" binding:"max=255"`
	Price       int64     `json:"price" binding:"gte=0"`
	Quota       int       `json:"quota" binding:"required,gt=0"`
	SalesStart  time.Time `json:"sales_start" binding:"required"`
	SalesEnd    time.Time `json:"sales_end" binding:"required"`
}

type TicketTypeResponse struct {
	ID          uint      `json:"id"`
	EventID     uint      `json:"event_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       int64     `json:"price"`
	Quota       int       `json:"quota"`
	Sold        int       `json:"sold"`
	SalesStart  time.Time `json:"sales_start"`
	SalesEnd    time.Time `json:"sales_end"`
}

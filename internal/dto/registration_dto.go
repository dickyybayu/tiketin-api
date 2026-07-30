package dto

import "time"

type CreateRegistrationRequest struct {
	TicketTypeID uint `json:"ticket_type_id" binding:"required"`
}

type RegistrationResponse struct {
	ID        uint               `json:"id"`
	User      UserResponse       `json:"user"`
	Event     EventSummary       `json:"event"`
	Ticket    TicketTypeResponse `json:"ticket"`
	Status    string             `json:"status"`
	CreatedAt time.Time          `json:"created_at"`
}

type EventSummary struct {
	ID       uint      `json:"id"`
	Title    string    `json:"title"`
	Slug     string    `json:"slug"`
	Location string    `json:"location"`
	StartAt  time.Time `json:"start_at"`
	EndAt    time.Time `json:"end_at"`
	Status   string    `json:"status"`
}

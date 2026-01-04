package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateEventRequest struct {
	Title                 string    `json:"title" validate:"required,min=3,max=255"`
	Description           string    `json:"description,omitempty"`
	EventAt               time.Time `json:"event_at" validate:"required"`
	TotalSeats            int       `json:"total_seats" validate:"required,gt=0"`
	BookingTimeoutMinutes int       `json:"booking_timeout_minutes" binding:"required,min=1,max=1440"`
}
type CreateEventResponse struct {
	ID                    uuid.UUID `json:"id"`
	Title                 string    `json:"title"`
	Description           string    `json:"description,omitempty"`
	EventAt               time.Time `json:"event_at"`
	TotalSeats            int       `json:"total_seats"`
	FreeSeats             int       `json:"free_seats,omitempty"`
	CreatedAt             time.Time `json:"created_at"`
	BookingTimeoutMinutes int       `json:"booking_timeout_minutes"`
}

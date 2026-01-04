package dto

import (
	"time"

	"github.com/google/uuid"
)

type GetEventRequest struct {
	ID uuid.UUID `json:"id"`
}

type GetEventResponse struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	EventAt     time.Time `json:"event_at"`
	TotalSeats  int       `json:"total_seats"`
	FreeSeats   int       `json:"free_seats"`
	BookedSeats int       `json:"booked_seats"`
	CreatedAt   time.Time `json:"created_at"`
}

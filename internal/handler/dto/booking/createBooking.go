package dto

import (
	"time"

	"github.com/google/uuid"
)

type BookSeatsRequest struct {
	EventID uuid.UUID `json:"event_id"`
	UserID  uuid.UUID `json:"user_id" binding:"required"`
	Seats   int       `json:"seats" binding:"required,min=1"`
}

type BookSeatsResponse struct {
	BookingID uuid.UUID `json:"booking_id"`
	EventID   uuid.UUID `json:"event_id"`
	Seats     int       `json:"seats"`
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at"`
}

package dto

import (
	"time"

	"github.com/google/uuid"
)

type QueueMessage struct {
	Type        string     `json:"type"` // booking.created / booking.confirmed / booking.expired
	BookingID   uuid.UUID  `json:"booking_id"`
	EventID     uuid.UUID  `json:"event_id"`
	PlacesCount int        `json:"places_count,omitempty"`
	UserID      uuid.UUID  `json:"user_id"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

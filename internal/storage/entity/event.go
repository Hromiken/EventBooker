package entity

import (
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID                    uuid.UUID `json:"id" db:"id"`
	Title                 string    `json:"title" db:"title"`
	Description           string    `json:"description" db:"description"`
	Date                  time.Time `json:"date" db:"date"`
	TotalSeats            int       `json:"total_seats" db:"total_seats"`
	AvailableSeats        int       `json:"available" db:"available_seats"`
	CreatedAt             time.Time `json:"created_at" db:"created_at"`
	UpdatedAt             time.Time `json:"updated_at" db:"updated_at"`
	BookingTimeoutMinutes int       `json:"booking_timeout_minutes" db:"booking_timeout_minutes"`
}

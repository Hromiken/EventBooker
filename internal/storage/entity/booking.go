package entity

import (
	"time"

	"github.com/google/uuid"
)

type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusConfirmed BookingStatus = "confirmed"
	BookingStatusCancelled BookingStatus = "cancelled"
	BookingStatusExpired   BookingStatus = "expired"
)

type Booking struct {
	ID                 uuid.UUID     `json:"id" db:"id"`
	EventID            uuid.UUID     `json:"event_id" db:"event_id"`
	UserID             uuid.UUID     `json:"user_id" db:"user_id"`
	Seats              int           `json:"seats" db:"seats"`
	Status             BookingStatus `json:"status" db:"status"`
	ExpiresAt          time.Time     `json:"expires_at" db:"expires_at"`
	ReservationTimeout int           `json:"reservation_timeout" db:"reservation_timeout"`
	CreatedAt          time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at" db:"updated_at"`
}

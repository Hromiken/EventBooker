package dto

import "github.com/google/uuid"

type ConfirmBookingRequest struct {
	BookingID uuid.UUID `json:"booking_id"`
}

type ConfirmBookingResponse struct {
	BookingID uuid.UUID `json:"booking_id"`
	Status    string    `json:"status"`
}

package validation

import (
	"eventBooker/internal/storage/entity"
	"time"
)

func ValidateZeroSeatsChosen(booking *entity.Booking) error {
	if booking.Seats <= 0 {
		return entity.ErrZeroSeatsChosen
	}

	return nil
}

func ValidateAvailableSeats(available, requested int) error {
	if requested > available {
		return entity.ErrNotEnoughSeats
	}
	return nil
}

func ValidateStatusAndExpiredTime(booking *entity.Booking) error {
	if booking.Status != entity.BookingStatusPending {
		return entity.ErrInvalidBookingStatus
	}

	if time.Now().After(booking.ExpiresAt) {
		return entity.ErrBookingExpired
	}
	return nil
}

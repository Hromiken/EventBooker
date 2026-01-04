package interfaces

import (
	"context"
	"eventBooker/internal/storage/entity"
)

type BookingEventPublisher interface {
	BookingExpired(ctx context.Context, booking *entity.Booking) error
	BookingConfirmed(ctx context.Context, b *entity.Booking) error
	BookingCreated(ctx context.Context, booking *entity.Booking) error
}

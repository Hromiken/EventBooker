package interfaces

import (
	"context"
	"eventBooker/internal/storage/entity"

	"github.com/google/uuid"
)

type BookingRepository interface {
	CreateBooking(ctx context.Context, booking *entity.Booking) (*entity.Booking, error)
	GetBookingByID(ctx context.Context, id uuid.UUID) (*entity.Booking, error)
	GetBookingByEventAndUser(ctx context.Context, eventID, userID uuid.UUID) (*entity.Booking, error)
	UpdateBookingStatus(ctx context.Context, id uuid.UUID, status entity.BookingStatus) error
	DeleteBooking(ctx context.Context, id uuid.UUID) error

	GetBookingByIDWithLock(ctx context.Context, id uuid.UUID) (*entity.Booking, error)
	ExpireOutdatedBookings(ctx context.Context) ([]*entity.Booking, error)
}

type EventRepository interface {
	CreateEvent(ctx context.Context, event *entity.Event) (*entity.Event, error)
	GetEventByID(ctx context.Context, id uuid.UUID) (*entity.Event, error)
	GetAllEvents(ctx context.Context) ([]*entity.Event, error)
	GetEventByIDWithLock(ctx context.Context, id uuid.UUID) (*entity.Event, error)
	UpdateEvent(ctx context.Context, event *entity.Event) error
	DeleteEventByID(ctx context.Context, id uuid.UUID) error
	UpdateEventSeats(ctx context.Context, eventID uuid.UUID, seats int) error
}

type UserRepository interface {
	CreateUser(ctx context.Context, user *entity.User) (uuid.UUID, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	GetUserByEmail(ctx context.Context, email string) (*entity.User, error)
	GetUserByTelegramID(ctx context.Context, telegramID string) (*entity.User, error)
}

package interfaces

import (
	"context"
	dtoBooking "eventBooker/internal/handler/dto/booking"
	dtoEvent "eventBooker/internal/handler/dto/event"
	dtoUser "eventBooker/internal/handler/dto/user"
)

type BookingService interface {
	CreateBooking(ctx context.Context, request dtoBooking.BookSeatsRequest) (dtoBooking.BookSeatsResponse, error)
	ConfirmBooking(ctx context.Context, request dtoBooking.ConfirmBookingRequest) (dtoBooking.ConfirmBookingResponse, error)
}

type EventService interface {
	CreateEvent(ctx context.Context, req dtoEvent.CreateEventRequest) (dtoEvent.CreateEventResponse, error)
	GetEvent(ctx context.Context, req dtoEvent.GetEventRequest) (dtoEvent.GetEventResponse, error)
	GetAllEvents(ctx context.Context) ([]dtoEvent.GetEventResponse, error)
}

type UserService interface {
	CreateUser(ctx context.Context, req dtoUser.CreateUserRequest) (dtoUser.CreateUserResponse, error)
	GetUserByID(ctx context.Context, req dtoUser.GetUserRequest) (dtoUser.GetUserResponse, error)
}

package interfaces

import (
	"context"
	"eventBooker/internal/handler/dto"
)

type Notifier interface {
	SendBookingCreated(ctx context.Context, q dto.QueueMessage) error
	SendBookingConfirmed(ctx context.Context, q dto.QueueMessage) error
	SendBookingExpired(ctx context.Context, q dto.QueueMessage) error
}

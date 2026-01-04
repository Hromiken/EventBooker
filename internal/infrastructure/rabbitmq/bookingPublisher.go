package rabbitmq

import (
	"context"
	"eventBooker/internal/handler/dto"
	"eventBooker/internal/storage/entity"
)

type BookingPublisher struct {
	rabbit *RabbitMq
}

func NewBookingPublisher(rabbit *RabbitMq) *BookingPublisher {
	return &BookingPublisher{
		rabbit: rabbit,
	}
}

func (p *BookingPublisher) BookingExpired(ctx context.Context, b *entity.Booking) error {
	msg := dto.QueueMessage{
		Type:      "booking.expired",
		BookingID: b.ID,
		UserID:    b.UserID,
		EventID:   b.EventID,
	}

	return p.rabbit.Publish(ctx, msg)
}

func (p *BookingPublisher) BookingConfirmed(ctx context.Context, b *entity.Booking) error {
	msg := dto.QueueMessage{
		Type:      "booking.confirmed",
		BookingID: b.ID,
		UserID:    b.UserID,
		EventID:   b.EventID,
	}

	return p.rabbit.Publish(ctx, msg)
}

func (p *BookingPublisher) BookingCreated(ctx context.Context, b *entity.Booking) error {
	msg := dto.QueueMessage{
		Type:        "booking.created",
		BookingID:   b.ID,
		UserID:      b.UserID,
		EventID:     b.EventID,
		PlacesCount: b.Seats,
		ExpiresAt:   &b.ExpiresAt,
	}

	return p.rabbit.Publish(ctx, msg)
}

package rabbitmq

import (
	"context"
	"encoding/json"
	"eventBooker/internal/handler/dto"
	"eventBooker/internal/service/interfaces"
)

type BookingConsumer struct {
	publisher   *BookingPublisher
	notifier    interfaces.Notifier
	bookingRepo interfaces.BookingRepository
}

func NewBookingConsumer(publisher *BookingPublisher, notifier interfaces.Notifier, bookingRepo interfaces.BookingRepository) *BookingConsumer {
	return &BookingConsumer{
		publisher:   publisher,
		notifier:    notifier,
		bookingRepo: bookingRepo,
	}

}

func (c *BookingConsumer) Start(ctx context.Context) error {
	msgs, err := c.publisher.rabbit.Consume(ctx)
	if err != nil {
		return err
	}

	go func() {
		for m := range msgs {
			var q dto.QueueMessage
			err = json.Unmarshal(m, &q)
			if err != nil {
				continue
			}

			switch q.Type {
			case "booking.created":
				_ = c.notifier.SendBookingCreated(ctx, q)

			case "booking.confirmed":
				_ = c.notifier.SendBookingConfirmed(ctx, q)

			case "booking.expired":
				_ = c.notifier.SendBookingExpired(ctx, q)
			}
		}
	}()

	return nil
}

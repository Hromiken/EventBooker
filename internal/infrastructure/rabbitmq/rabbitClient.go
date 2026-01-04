package rabbitmq

import (
	"context"
	"encoding/json"
	"eventBooker/internal/handler/dto"
	"fmt"
)

func (r *RabbitMq) Publish(ctx context.Context, booking dto.QueueMessage) error {
	if r.publisher == nil {
		return fmt.Errorf("rabbitmq publisher is not initialized")
	}

	body, err := json.Marshal(booking)
	if err != nil {
		return fmt.Errorf("marshal booking: %w", err)
	}

	return r.publisher.Publish(
		ctx,
		body,
		"bookings",
	)
}

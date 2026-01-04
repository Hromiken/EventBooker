package rabbitmq

import (
	"context"
	config2 "eventBooker/config"
	"fmt"

	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/wb-go/wbf/rabbitmq"
	"github.com/wb-go/wbf/retry"
	"github.com/wb-go/wbf/zlog"
)

type RabbitMq struct {
	publisher *rabbitmq.Publisher
	consumer  <-chan amqp.Delivery
	client    *rabbitmq.RabbitClient
}

func New(cfg config2.RabbitConfig) *RabbitMq {
	publisher, deliveries, client, err := initProducerAndConsumer(&cfg)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("failed to initialize RabbitMQ, running without queue functionality")
		return &RabbitMq{
			publisher: nil,
			consumer:  nil,
			client:    nil}
	}

	return &RabbitMq{
		publisher: publisher,
		consumer:  deliveries,
		client:    client,
	}
}

func (r *RabbitMq) Consume(ctx context.Context) (<-chan []byte, error) {
	if r.consumer == nil {
		return nil, fmt.Errorf("rabbitmq consumer is not initialized")
	}

	messages := make(chan []byte, 100)

	go func() {
		for {
			select {
			case <-ctx.Done():
				close(messages)
				return
			default:
				next, ok := <-r.consumer
				if !ok {
					return
				}

				messages <- next.Body

				if err := next.Ack(false); err != nil {
					zlog.Logger.Error().Msg("ack failed: " + err.Error())
				}

			}
		}
	}()

	return messages, nil
}

func initProducerAndConsumer(cfg *config2.RabbitConfig) (*rabbitmq.Publisher, <-chan amqp.Delivery, *rabbitmq.RabbitClient, error) {
	url := fmt.Sprintf("amqp://guest:guest@%s:%s/", cfg.Host, cfg.Port)

	client, err := rabbitmq.NewClient(rabbitmq.ClientConfig{
		URL:          url,
		PublishRetry: retry.Strategy{Attempts: 3, Delay: time.Second, Backoff: 2},
		ConsumeRetry: retry.Strategy{Attempts: 3, Delay: time.Second, Backoff: 2},
	})
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create client: %w", err)
	}

	if err = client.DeclareQueue(
		"bookings",
		"bookings",
		"bookings",
		true,
		false,
		false,
		nil,
	); err != nil {
		return nil, nil, nil, fmt.Errorf("declare queue: %w", err)
	}

	publisher := rabbitmq.NewPublisher(client, "bookings", "application/json")

	ch, err := client.GetChannel()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get channel for consumer: %w", err)
	}
	if err = ch.Qos(1, 0, false); err != nil {
		return nil, nil, nil, fmt.Errorf("set qos: %w", err)
	}

	deliveries, err := ch.Consume(
		"bookings",
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("consume: %w", err)
	}

	return publisher, deliveries, client, nil
}

func (r *RabbitMq) Close() error {
	if r.client != nil {
		return r.client.Close()
	}
	return nil
}

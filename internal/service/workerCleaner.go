package service

import (
	"context"
	config2 "eventBooker/config"
	"eventBooker/internal/service/interfaces"
	"eventBooker/internal/storage/entity"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/wb-go/wbf/zlog"
)

type BookingCleaner struct {
	bookingRepo interfaces.BookingRepository
	txManager   interfaces.TxManager
	scheduler   gocron.Scheduler
	config      config2.CronConfig
	publisher   interfaces.BookingEventPublisher
}

func NewBookingCleaner(booking interfaces.BookingRepository, txManager interfaces.TxManager, scheduler gocron.Scheduler, cfg config2.CronConfig, r interfaces.BookingEventPublisher) *BookingCleaner {
	return &BookingCleaner{
		bookingRepo: booking,
		txManager:   txManager,
		scheduler:   scheduler,
		config:      config2.CronConfig{DurationSuccess: cfg.DurationSuccess},
		publisher:   r,
	}
}

func (b *BookingCleaner) StartWorker(_ context.Context) error {
	log := zlog.Logger

	_, err := b.scheduler.NewJob(
		gocron.DurationJob(b.config.DurationSuccess),
		gocron.NewTask(func() {
			jobCtx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()

			var expired []*entity.Booking

			err := b.txManager.WithinTx(jobCtx, func(txCtx context.Context) error {
				var err error
				expired, err = b.bookingRepo.ExpireOutdatedBookings(txCtx)
				return err
			})

			if err != nil {
				log.Error().
					Err(err).
					Msg("expire bookings failed")
				return
			}

			if len(expired) == 0 {
				return
			}

			log.Info().
				Int("count", len(expired)).
				Msg("expired bookings cleaned")

			for _, book := range expired {
				err = b.publisher.BookingExpired(jobCtx, book)
				if err != nil {
					log.Error().
						Err(err).
						Str("booking_id", book.ID.String()).
						Msg("failed to publish expired booking")
				}
			}
		}),
		gocron.WithName("expire-outdated-bookings"),
	)

	if err != nil {
		return err
	}

	b.scheduler.Start()
	return nil
}

package service

import (
	"context"
	"eventBooker/internal/handler/dto/booking"
	"eventBooker/internal/service/interfaces"
	"eventBooker/internal/service/validation"
	"eventBooker/internal/storage/entity"
	"time"

	"github.com/wb-go/wbf/zlog"
)

type BookingService struct {
	bookingRepo interfaces.BookingRepository
	eventRepo   interfaces.EventRepository
	txManager   interfaces.TxManager
	notifier    interfaces.Notifier

	publisher interfaces.BookingEventPublisher
}

// NewBookingService создает новый экземпляр BookingService
func NewBookingService(bookingRepo interfaces.BookingRepository, eventRepo interfaces.EventRepository, notifier interfaces.Notifier, txManager interfaces.TxManager, queue interfaces.BookingEventPublisher) *BookingService {
	return &BookingService{
		bookingRepo: bookingRepo,
		eventRepo:   eventRepo,
		txManager:   txManager,
		notifier:    notifier,
		publisher:   queue,
	}
}

// CreateBooking - создать бронь (POST /events/{id}/book.
func (s BookingService) CreateBooking(ctx context.Context, request dto.BookSeatsRequest) (dto.BookSeatsResponse, error) {
	log := zlog.Logger

	var booking *entity.Booking
	err := s.txManager.WithinTx(ctx, func(ctx context.Context) error {
		b := transformReqToBook(request)

		err := validation.ValidateZeroSeatsChosen(&b)
		if err != nil {
			log.Error().Err(err).Msg("Zero seats chosen")
			return err
		}

		event, err := s.eventRepo.GetEventByIDWithLock(ctx, b.EventID)
		if err != nil {
			log.Error().Err(err).Msg("Get event by id")
			return err
		}

		b.ExpiresAt = time.Now().Add(
			time.Minute * time.Duration(event.BookingTimeoutMinutes),
		)
		b.ReservationTimeout = event.BookingTimeoutMinutes

		err = validation.ValidateAvailableSeats(event.AvailableSeats, b.Seats)
		if err != nil {
			log.Error().Err(err).Msg("Validate available seats")
			return err
		}

		err = s.eventRepo.UpdateEventSeats(ctx, b.EventID, b.Seats)
		if err != nil {
			log.Error().Err(err).Msg("Booking repository failed to update event")
			return err
		}

		created, err := s.bookingRepo.CreateBooking(ctx, &b)
		if err != nil {
			log.Error().Err(err).Msg("Booking repository failed to create booking")
			return err
		}
		booking = created
		log.Info().Msg("Booking created")

		log.Info().Msg("Event available seats updated")
		return nil
	})
	if err != nil {
		log.Error().Err(err).Msg("Booking repository failed to create booking")
		return dto.BookSeatsResponse{}, err
	}

	response := dto.BookSeatsResponse{
		BookingID: booking.ID,
		EventID:   booking.EventID,
		Seats:     booking.Seats,
		Status:    string(booking.Status),
		ExpiresAt: booking.ExpiresAt,
	}

	err = s.publisher.BookingCreated(ctx, booking)
	if err != nil {
		zlog.Logger.Error().
			Err(err).
			Str("booking_id", booking.ID.String()).
			Msg("failed to publish booking to publisher")
	}

	return response, nil
}

// ConfirmBooking - оплата брони (POST /events/{id}/confirm).
func (s BookingService) ConfirmBooking(ctx context.Context, request dto.ConfirmBookingRequest) (dto.ConfirmBookingResponse, error) {
	log := zlog.Logger

	var booking *entity.Booking
	err := s.txManager.WithinTx(ctx, func(ctx context.Context) error {

		b, err := s.bookingRepo.GetBookingByIDWithLock(ctx, request.BookingID)
		if err != nil {
			log.Error().Err(err).Msg("Booking repository failed to get booking")
			return err
		}
		booking = b

		err = validation.ValidateStatusAndExpiredTime(b)
		if err != nil {
			log.Error().Err(err).Msg("Booking repository failed to validate expired time")
			return err
		}

		err = s.bookingRepo.UpdateBookingStatus(ctx, b.ID, entity.BookingStatusConfirmed)
		if err != nil {
			log.Error().Err(err).Msg("Booking repository failed to update booking status")
			return err
		}
		log.Info().Str("booking_id", b.ID.String()).
			Msg("booking confirmed")

		return nil
	})
	if err != nil {
		log.Error().Err(err).Msg("Booking repository failed to confirm booking")
		return dto.ConfirmBookingResponse{}, err
	}

	response := dto.ConfirmBookingResponse{
		BookingID: booking.ID,
		Status:    string(entity.BookingStatusConfirmed),
	}

	err = s.publisher.BookingConfirmed(ctx, booking)
	if err != nil {
		log.Error().Err(err).Msg("failed to publish booking to publisher")
	}

	return response, nil
}

func transformReqToBook(req dto.BookSeatsRequest) entity.Booking {
	now := time.Now()

	return entity.Booking{
		EventID:   req.EventID,
		UserID:    req.UserID,
		Seats:     req.Seats,
		Status:    entity.BookingStatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

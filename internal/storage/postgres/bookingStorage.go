package postgres

import (
	"context"
	"database/sql"
	"errors"
	"eventBooker/internal/service/interfaces"
	"eventBooker/internal/storage/entity"

	"github.com/google/uuid"
)

type BookingRepository struct {
	db *sql.DB
}

func NewBookingRepository(db *sql.DB) interfaces.BookingRepository {
	return &BookingRepository{db: db}
}

// CreateBooking - создает новую бронь.
func (r *BookingRepository) CreateBooking(ctx context.Context, booking *entity.Booking) (*entity.Booking, error) {
	exec := executorFromCtx(ctx, r.db)
	query := `
		INSERT INTO wb.bookings (
			event_id, user_id, seats, status, expires_at,
			reservation_timeout, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id
	`

	err := exec.QueryRowContext(ctx, query,
		booking.EventID,
		booking.UserID,
		booking.Seats,
		booking.Status,
		booking.ExpiresAt,
		booking.ReservationTimeout,
		booking.CreatedAt,
		booking.UpdatedAt,
	).Scan(&booking.ID)
	if err != nil {
		return nil, err
	}

	return booking, nil
}

// GetBookingByID - получить бронь по ее id.
func (r *BookingRepository) GetBookingByID(ctx context.Context, id uuid.UUID) (*entity.Booking, error) {
	query := `SELECT id, event_id, user_id, seats, status, expires_at, reservation_timeout, created_at, updated_at  FROM wb.bookings WHERE id = $1`

	var booking entity.Booking
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&booking.ID,
		&booking.EventID,
		&booking.UserID,
		&booking.Seats,
		&booking.Status,
		&booking.ExpiresAt,
		&booking.ReservationTimeout,
		&booking.CreatedAt,
		&booking.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrBookingNotFound
		}
		return nil, err
	}
	return &booking, nil
}

// GetBookingByEventAndUser - получить бронь по id события и id пользователя.
func (r *BookingRepository) GetBookingByEventAndUser(ctx context.Context, eventID, userID uuid.UUID) (*entity.Booking, error) {
	query := `SELECT id, event_id, user_id, seats, status, expires_at, reservation_timeout, created_at, updated_at  FROM wb.bookings WHERE event_id = $1 AND user_id = $2`

	var booking entity.Booking
	err := r.db.QueryRowContext(ctx, query, eventID, userID).Scan(
		&booking.ID,
		&booking.EventID,
		&booking.UserID,
		&booking.Seats,
		&booking.Status,
		&booking.ExpiresAt,
		&booking.ReservationTimeout,
		&booking.CreatedAt,
		&booking.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrBookingNotFound
		}
		return nil, err
	}
	return &booking, nil
}

// UpdateBookingStatus - обновить статус брони по id и status.
func (r *BookingRepository) UpdateBookingStatus(ctx context.Context, id uuid.UUID, status entity.BookingStatus) error {
	exec := executorFromCtx(ctx, r.db)
	query := `
		UPDATE wb.bookings
		SET status = $1,
		    updated_at = now()
		WHERE id = $2
		  AND status = 'pending'
		  AND expires_at > now()
	`

	res, err := exec.ExecContext(ctx, query, status, id)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return entity.ErrZeroArrowsAffected
	}
	if rows == 0 {
		return entity.ErrBookingAlreadyProcessed
	}

	return nil
}

// DeleteBooking - удалить бронь по id.
func (r *BookingRepository) DeleteBooking(ctx context.Context, id uuid.UUID) error {
	exec := executorFromCtx(ctx, r.db)

	query := `DELETE FROM wb.bookings WHERE id = $1`
	res, err := exec.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return entity.ErrDatabaseError
	}
	if rows == 0 {
		return entity.ErrZeroArrowsAffected
	}

	return nil
}

// ExpireOutdatedBookings - Очистить брони, у которых вышел срок.
func (r *BookingRepository) ExpireOutdatedBookings(ctx context.Context) ([]*entity.Booking, error) {
	exec := executorFromCtx(ctx, r.db)

	rows, err := exec.QueryContext(ctx, `
		SELECT id, event_id, user_id, seats
		FROM wb.bookings
		WHERE status = 'pending'
		  AND expires_at < now()
		FOR UPDATE SKIP LOCKED
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var expired []*entity.Booking

	for rows.Next() {
		var b entity.Booking
		err = rows.Scan(&b.ID, &b.EventID, &b.UserID, &b.Seats)
		if err != nil {
			return nil, err
		}
		expired = append(expired, &b)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	for _, b := range expired {
		_, err = exec.ExecContext(ctx, `
			UPDATE wb.events
			SET available_seats = available_seats + $1
			WHERE id = $2
		`, b.Seats, b.EventID)
		if err != nil {
			return nil, err
		}

		_, err = exec.ExecContext(ctx, `
			UPDATE wb.bookings
			SET status = 'expired',
			    updated_at = now()
			WHERE id = $1
		`, b.ID)
		if err != nil {
			return nil, err
		}
	}

	return expired, nil
}

// GetBookingByIDWithLock - извлекает бронирование по ID и блокирует строку (SELECT FOR UPDATE).
func (r *BookingRepository) GetBookingByIDWithLock(ctx context.Context, id uuid.UUID) (*entity.Booking, error) {
	exec := executorFromCtx(ctx, r.db)

	query := `
		SELECT id, event_id, user_id, seats, status, expires_at, reservation_timeout, created_at, updated_at
		FROM wb.bookings
		WHERE id = $1
		FOR UPDATE
	`

	var booking entity.Booking
	err := exec.QueryRowContext(ctx, query, id).Scan(
		&booking.ID,
		&booking.EventID,
		&booking.UserID,
		&booking.Seats,
		&booking.Status,
		&booking.ExpiresAt,
		&booking.ReservationTimeout,
		&booking.CreatedAt,
		&booking.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrBookingNotFound
		}
		return nil, err
	}

	return &booking, nil
}

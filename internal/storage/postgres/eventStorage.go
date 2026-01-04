package postgres

import (
	"context"
	"database/sql"
	"errors"
	"eventBooker/internal/service/interfaces"
	"eventBooker/internal/storage/entity"

	"github.com/google/uuid"
)

type EventRepository struct {
	db *sql.DB
}

func NewEventRepository(db *sql.DB) interfaces.EventRepository {
	return &EventRepository{db: db}
}

// CreateEvent - создает новое событие.
func (e *EventRepository) CreateEvent(ctx context.Context, event *entity.Event) (*entity.Event, error) {
	exec := executorFromCtx(ctx, e.db)
	query := `
		INSERT INTO wb.events (title, description, date, total_seats, available_seats, booking_timeout_minutes)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, total_seats, available_seats;

	`

	err := exec.QueryRowContext(ctx, query,
		event.Title,
		event.Description,
		event.Date,
		event.TotalSeats,
		event.AvailableSeats,
		event.BookingTimeoutMinutes,
	).Scan(&event.ID, &event.CreatedAt, &event.TotalSeats, &event.AvailableSeats)
	if err != nil {
		return nil, entity.ErrDatabaseError
	}

	return event, nil
}

// GetAllEvents - получить все события.
func (e *EventRepository) GetAllEvents(ctx context.Context) ([]*entity.Event, error) {
	query := `
		SELECT id, title, description, date, total_seats, available_seats, booking_timeout_minutes, created_at
		FROM wb.events
		ORDER BY date
	`

	exec := executorFromCtx(ctx, e.db)
	rows, err := exec.QueryContext(ctx, query)
	if err != nil {
		return nil, entity.ErrDatabaseError
	}
	defer rows.Close()

	var events []*entity.Event
	for rows.Next() {
		var event entity.Event
		err = rows.Scan(&event.ID, &event.Title, &event.Description, &event.Date, &event.TotalSeats, &event.AvailableSeats, &event.BookingTimeoutMinutes, &event.CreatedAt)
		if err != nil {
			return nil, entity.ErrDatabaseError
		}
		events = append(events, &event)
	}
	return events, nil
}

// GetEventByID - получить событие по id.
func (e *EventRepository) GetEventByID(ctx context.Context, id uuid.UUID) (*entity.Event, error) {
	query := `
				SELECT id, title, description, date, total_seats, available_seats, created_at, updated_at, booking_timeout_minutes 
				FROM wb.events
				WHERE id = $1`

	var event entity.Event
	err := e.db.QueryRowContext(ctx, query, id).Scan(
		&event.ID,
		&event.Title,
		&event.Description,
		&event.Date,
		&event.TotalSeats,
		&event.AvailableSeats,
		&event.CreatedAt,
		&event.UpdatedAt,
		&event.BookingTimeoutMinutes,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrEventNotFound
		}
		return nil, entity.ErrDatabaseError
	}
	return &event, nil
}

// GetEventByIDWithLock - получить событие с блокировкой строки
func (e *EventRepository) GetEventByIDWithLock(ctx context.Context, id uuid.UUID) (*entity.Event, error) {
	exec := executorFromCtx(ctx, e.db)

	query := `
        SELECT id, title, description, date, total_seats, available_seats, created_at, updated_at, booking_timeout_minutes
        FROM wb.events
        WHERE id = $1
        FOR UPDATE
    `

	var event entity.Event
	err := exec.QueryRowContext(ctx, query, id).Scan(
		&event.ID,
		&event.Title,
		&event.Description,
		&event.Date,
		&event.TotalSeats,
		&event.AvailableSeats,
		&event.CreatedAt,
		&event.UpdatedAt,
		&event.BookingTimeoutMinutes,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrEventNotFound
		}
		return nil, entity.ErrDatabaseError
	}

	return &event, nil
}

// UpdateEvent - обновить событие.
func (e *EventRepository) UpdateEvent(ctx context.Context, event *entity.Event) error {
	exec := executorFromCtx(ctx, e.db)
	query := `
		UPDATE wb.events
		SET
			title = $1,
			description = $2,
			date = $3,
			total_seats = $4,
			available_seats = $5,
			updated_at = now(),
		    booking_timeout_minutes = $6
		WHERE id = $7
	`

	res, err := exec.ExecContext(ctx, query,
		event.Title,
		event.Description,
		event.Date,
		event.TotalSeats,
		event.AvailableSeats,
		event.BookingTimeoutMinutes,
		event.ID,
	)
	if err != nil {
		return entity.ErrDatabaseError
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

// DeleteEventByID - удалить событие по id.
func (e *EventRepository) DeleteEventByID(ctx context.Context, id uuid.UUID) error {
	exec := executorFromCtx(ctx, e.db)

	query := `DELETE FROM wb.events WHERE id = $1`
	result, err := exec.ExecContext(ctx, query, id)
	if err != nil {
		return entity.ErrDatabaseError
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return entity.ErrDatabaseError
	}
	if rows == 0 {
		return entity.ErrZeroArrowsAffected
	}

	return nil
}

// UpdateEventSeats - обновить общее количество мест у события.
func (e *EventRepository) UpdateEventSeats(ctx context.Context, eventID uuid.UUID, seats int) error {
	if seats <= 0 {
		return entity.ErrZeroSeatsChosen
	}

	exec := executorFromCtx(ctx, e.db)

	query := `UPDATE wb.events
	SET available_seats = available_seats - $1
	WHERE id = $2 AND available_seats >= $1`

	result, err := exec.ExecContext(ctx, query, seats, eventID)
	if err != nil {
		return entity.ErrDatabaseError
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return entity.ErrDatabaseError
	}
	if rows == 0 {
		return entity.ErrZeroArrowsAffected
	}

	return nil
}

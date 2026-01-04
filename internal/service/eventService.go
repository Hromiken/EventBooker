package service

import (
	"context"
	"eventBooker/internal/handler/dto/event"
	"eventBooker/internal/service/interfaces"
	"eventBooker/internal/storage/entity"

	"github.com/wb-go/wbf/zlog"
)

type EventService struct {
	eventRepo interfaces.EventRepository
}

func NewEventService(eventRepo interfaces.EventRepository) *EventService {
	return &EventService{eventRepo: eventRepo}
}

// CreateEvent - создает событие.
func (e *EventService) CreateEvent(ctx context.Context, req dto.CreateEventRequest) (dto.CreateEventResponse, error) {
	log := zlog.Logger

	t := transformCreateReqToEvent(req)
	event, err := e.eventRepo.CreateEvent(ctx, &t)
	if err != nil {
		log.Error().Err(err).Msg("error creating event")
		return dto.CreateEventResponse{}, err
	}

	response := dto.CreateEventResponse{
		ID:                    event.ID,
		Title:                 event.Title,
		Description:           event.Description,
		EventAt:               event.Date,
		TotalSeats:            event.TotalSeats,
		CreatedAt:             event.CreatedAt,
		BookingTimeoutMinutes: event.BookingTimeoutMinutes,
	}

	return response, nil
}

// GetEvent - получить событие.
func (e *EventService) GetEvent(ctx context.Context, req dto.GetEventRequest) (dto.GetEventResponse, error) {
	log := zlog.Logger

	event, err := e.eventRepo.GetEventByID(ctx, req.ID)
	if err != nil {
		log.Error().Err(err).Msg("error getting event")
		return dto.GetEventResponse{}, err
	}

	resp := transformEventToResponse(event)

	return resp, nil

}

// GetAllEvents - получить все события.
func (e *EventService) GetAllEvents(ctx context.Context) ([]dto.GetEventResponse, error) {
	log := zlog.Logger

	events, err := e.eventRepo.GetAllEvents(ctx)
	if err != nil {
		log.Error().Err(err).Msg("error getting events")
		return []dto.GetEventResponse{}, err
	}

	var resp []dto.GetEventResponse
	for _, event := range events {
		resp = append(resp, transformEventToResponse(event))
	}
	return resp, nil
}

func transformCreateReqToEvent(request dto.CreateEventRequest) (result entity.Event) {
	result.Title = request.Title
	result.Description = request.Description
	result.Date = request.EventAt
	result.TotalSeats = request.TotalSeats
	result.AvailableSeats = request.TotalSeats
	result.BookingTimeoutMinutes = request.BookingTimeoutMinutes

	return result
}

func transformEventToResponse(event *entity.Event) (res dto.GetEventResponse) {
	res.ID = event.ID
	res.Title = event.Title
	res.Description = event.Description
	res.EventAt = event.Date
	res.TotalSeats = event.TotalSeats
	res.CreatedAt = event.CreatedAt
	res.FreeSeats = event.AvailableSeats
	res.BookedSeats = event.TotalSeats - event.AvailableSeats
	res.CreatedAt = event.CreatedAt
	return res
}

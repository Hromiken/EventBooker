package handler

import (
	"eventBooker/internal/handler/dto"
	dtoEvent "eventBooker/internal/handler/dto/event"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

// CreateEvent - events/.
func (h *Handler) CreateEvent(c *ginext.Context) {
	var createEvent dtoEvent.CreateEventRequest

	err := c.ShouldBindJSON(&createEvent)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("bind json failed")
		dto.BadRequest(c, err)
		return
	}

	zlog.Logger.Info().Interface("createEvent", createEvent).Msg("CreateEvent")

	event, err := h.eventService.CreateEvent(c.Request.Context(), createEvent)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("CreateEvent failed")
		dto.Internal(c, err)
		return
	}

	zlog.Logger.Info().Interface("event", event).Msg("CreateEvent success")
	dto.OK(c, event)
}

// GetEventByID - /:id.
func (h *Handler) GetEventByID(c *ginext.Context) {
	eventID, err := parseUUIDParam(c, "id")
	if err != nil {
		zlog.Logger.Error().Interface("eventID", eventID).Msg(err.Error())
		dto.BadRequest(c, err)
		return
	}

	var request dtoEvent.GetEventRequest
	request.ID = eventID
	response, err := h.eventService.GetEvent(c.Request.Context(), request)
	if err != nil {
		zlog.Logger.Error().Interface("eventID", eventID).Msg(err.Error())
		dto.BadRequest(c, err)
		return
	}

	zlog.Logger.Info().Interface("event", response).Msg("got event")
	dto.OK(c, response)
}

func (h *Handler) GetEvents(c *ginext.Context) {
	response, err := h.eventService.GetAllEvents(c.Request.Context())
	if err != nil {
		dto.BadRequest(c, err)
		return
	}

	zlog.Logger.Info().Interface("event", response).Msg("got event")
	dto.OK(c, response)
}

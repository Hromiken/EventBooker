package handler

import (
	"eventBooker/internal/handler/interfaces"
	"fmt"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

type Handler struct {
	eventService   interfaces.EventService
	bookingService interfaces.BookingService
	userService    interfaces.UserService
}

func NewHandler(eventService interfaces.EventService, bookingService interfaces.BookingService, userService interfaces.UserService) *Handler {
	return &Handler{
		eventService:   eventService,
		bookingService: bookingService,
		userService:    userService,
	}
}

func parseUUIDParam(c *ginext.Context, param string) (uuid.UUID, error) {
	idStr := c.Param(param)
	id, err := uuid.Parse(idStr)
	if err != nil {
		zlog.Logger.Error().Err(err).Interface(param, idStr).Msg("failed to parse UUID")
		return uuid.Nil, fmt.Errorf("invalid %s", param)
	}

	if id == uuid.Nil {
		zlog.Logger.Warn().Interface(param, id).Msg("missing UUID")
		return uuid.Nil, fmt.Errorf("missing %s", param)
	}

	return id, nil
}

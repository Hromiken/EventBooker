package handler

import (
	"eventBooker/internal/handler/dto"
	dtoBooking "eventBooker/internal/handler/dto/booking"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

// CreateBooking - events/:id/book.
func (h *Handler) CreateBooking(c *ginext.Context) {
	eventID, err := parseUUIDParam(c, "id")
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("missing or invalid event id")
		dto.BadRequest(c, err)
		return
	}

	var booking dtoBooking.BookSeatsRequest
	booking.EventID = eventID
	if err = c.ShouldBindJSON(&booking); err != nil {
		zlog.Logger.Error().Err(err).Msg("bind json failed")
		dto.BadRequest(c, err)
		return
	}

	booked, err := h.bookingService.CreateBooking(c.Request.Context(), booking)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("CreateBooking failed")
		dto.Internal(c, err)
		return
	}

	zlog.Logger.Info().Interface("booked", booked).Msg("CreateBooking success")
	dto.OK(c, booked)
}

// ConfirmBooking - bookings/:id/confirm
func (h *Handler) ConfirmBooking(c *ginext.Context) {
	bookingID, err := parseUUIDParam(c, "id")
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("missing or invalid booking id")
		dto.BadRequest(c, err)
		return
	}

	bookingConfirm := dtoBooking.ConfirmBookingRequest{
		BookingID: bookingID,
	}

	zlog.Logger.Info().
		Str("booking_id", bookingID.String()).
		Msg("Confirm Booking Payment")

	response, err := h.bookingService.ConfirmBooking(c.Request.Context(), bookingConfirm)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("ConfirmBooking failed")
		dto.Internal(c, err)
		return
	}

	zlog.Logger.Info().
		Interface("response", response).
		Msg("ConfirmBooking success")

	dto.OK(c, response)
}

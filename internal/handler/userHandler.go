package handler

import (
	dto "eventBooker/internal/handler/dto"
	dtoUser "eventBooker/internal/handler/dto/user"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

func (h *Handler) CreateUser(c *ginext.Context) {
	var req dtoUser.CreateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		zlog.Logger.Error().Err(err).Msg("bind json failed")
		dto.BadRequest(c, err)
		return
	}

	user, err := h.userService.CreateUser(c.Request.Context(), req)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("CreateUser failed")
		dto.Internal(c, err)
		return
	}

	zlog.Logger.Info().Interface("user", user).Msg("CreateUser success")
	dto.OK(c, user)
}

func (h *Handler) GetUserByID(c *ginext.Context) {
	userID, err := parseUUIDParam(c, "userId")
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("ParseUUIDParam failed")
		dto.BadRequest(c, err)
		return
	}

	var request dtoUser.GetUserRequest
	request.ID = userID

	response, err := h.userService.GetUserByID(c.Request.Context(), request)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("GetUserByID failed")
		dto.Internal(c, err)
		return
	}

	zlog.Logger.Info().Interface("user", response).Msg("GetUserByID success")
	dto.OK(c, response)
}

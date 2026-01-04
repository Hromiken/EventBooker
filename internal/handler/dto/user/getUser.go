package dto

import (
	"time"

	"github.com/google/uuid"
)

type GetUserRequest struct {
	ID uuid.UUID `json:"id"`
}

type GetUserResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	TelegramID  string    `json:"telegram_id"`
	CreatedDate time.Time `json:"created_date"`
}

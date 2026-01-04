package dto

import "github.com/google/uuid"

type CreateUserRequest struct {
	Name       string `json:"name" validate:"required,min=2,max=255"`
	Email      string `json:"email" validate:"required,email"`
	TelegramID string `json:"telegram_id,omitempty"`
}

type CreateUserResponse struct {
	ID         uuid.UUID `json:"id"`
	Email      string    `json:"email,omitempty"`
	Name       string    `json:"name"`
	TelegramID string    `json:"telegram_id,omitempty"`
}

package service

import (
	"context"
	dto "eventBooker/internal/handler/dto/user"
	"eventBooker/internal/service/interfaces"
	"eventBooker/internal/storage/entity"

	"github.com/wb-go/wbf/zlog"
)

type UserService struct {
	userRepo interfaces.UserRepository
}

func NewUserService(userRepo interfaces.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

// CreateUser - создать пользователя.
func (s *UserService) CreateUser(ctx context.Context, req dto.CreateUserRequest) (dto.CreateUserResponse, error) {
	log := zlog.Logger

	user := entity.User{
		Email:      req.Email,
		Name:       req.Name,
		TelegramID: req.TelegramID,
	}

	id, err := s.userRepo.CreateUser(ctx, &user)
	if err != nil {
		log.Error().Err(err).Msg("error creating user")
		return dto.CreateUserResponse{}, err
	}

	resp := dto.CreateUserResponse{
		ID:         id,
		Email:      user.Email,
		Name:       user.Name,
		TelegramID: user.TelegramID,
	}

	return resp, nil
}

// GetUserByID - получить пользователя по id.
func (s *UserService) GetUserByID(ctx context.Context, req dto.GetUserRequest) (dto.GetUserResponse, error) {
	log := zlog.Logger

	user, err := s.userRepo.GetUserByID(ctx, req.ID)
	if err != nil {
		log.Error().Err(err).Msg("error getting user")
		return dto.GetUserResponse{}, err
	}

	resp := transformUserToResponse(user)
	return resp, nil

}

func transformUserToResponse(user *entity.User) (res dto.GetUserResponse) {
	res.ID = user.ID
	res.Email = user.Email
	res.Name = user.Name
	res.TelegramID = user.TelegramID
	return res
}

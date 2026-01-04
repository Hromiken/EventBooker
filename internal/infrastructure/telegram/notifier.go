package telegram

import (
	"context"
	"eventBooker/internal/handler/dto"
	"eventBooker/internal/service/interfaces"
	"eventBooker/internal/storage/entity"
	"fmt"
)

type NotifierTelegram struct {
	bot      *Bot
	userRepo interfaces.UserRepository
}

func NewNotifier(bot *Bot, userRepo interfaces.UserRepository) *NotifierTelegram {
	return &NotifierTelegram{
		bot:      bot,
		userRepo: userRepo,
	}
}

func (n *NotifierTelegram) SendBookingExpired(ctx context.Context, q dto.QueueMessage) error {
	user, err := n.userRepo.GetUserByID(ctx, q.UserID)
	if err != nil {
		return err
	}

	if user.TelegramID == "" {
		return entity.ErrUserNotFound
	}

	return n.bot.Send(
		user.TelegramID,
		fmt.Sprintf(
			"⏰ Ваша бронь %s на мероприятие %s истекла",
			q.BookingID,
			q.EventID,
		),
	)
}

func (n *NotifierTelegram) SendBookingCreated(ctx context.Context, q dto.QueueMessage) error {
	user, err := n.userRepo.GetUserByID(ctx, q.UserID)
	if err != nil {
		return err
	}

	if user.TelegramID == "" {
		return entity.ErrUserNotFound
	}

	return n.bot.Send(
		user.TelegramID,
		fmt.Sprintf(
			"✅ Бронь создана!\nБронь %s на мероприятие %s оформлена.",
			q.BookingID,
			q.EventID,
		),
	)
}

func (n *NotifierTelegram) SendBookingConfirmed(ctx context.Context, q dto.QueueMessage) error {
	user, err := n.userRepo.GetUserByID(ctx, q.UserID)
	if err != nil {
		return err
	}

	if user.TelegramID == "" {
		return entity.ErrUserNotFound
	}

	return n.bot.Send(
		user.TelegramID,
		fmt.Sprintf(
			"🎟 Оплата подтверждена!\nБронь %s на мероприятие %s успешно оплачена 👍",
			q.BookingID,
			q.EventID,
		),
	)
}

package app

import (
	"context"
	"eventBooker/config"
	"eventBooker/internal/handler"
	"eventBooker/internal/handler/router"
	"eventBooker/internal/infrastructure/rabbitmq"
	"eventBooker/internal/infrastructure/telegram"
	"eventBooker/internal/service"
	"eventBooker/internal/storage/postgres"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/go-co-op/gocron/v2"
	"github.com/wb-go/wbf/zlog"
)

func RunApp() {
	cfg, err := config.NewAppConfig()
	if err != nil {
		panic(err)
	}

	zlog.Init()
	err = zlog.SetLevel(cfg.Logger.LogLevel)
	if err != nil {
		panic(err)
	}
	zlog.Logger.Info().Msg("Logger initialized")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	p, err := postgres.NewPostgresStorage(cfg.Database)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("Failed to connect to database")
		panic(err)
	}
	zlog.Logger.Info().Msg("Postgres initialized")

	r := rabbitmq.New(cfg.Rabbit)
	rabbitPublisher := rabbitmq.NewBookingPublisher(r)

	bookingStorage := postgres.NewBookingRepository(p)
	eventStorage := postgres.NewEventRepository(p)
	userStorage := postgres.NewUserRepository(p)

	telegramBot := telegram.NewBot(cfg.Telegram.BotToken)
	telegramNotifier := telegram.NewNotifier(telegramBot, userStorage)

	txManager := postgres.NewTxManager(p)
	bookingService := service.NewBookingService(bookingStorage, eventStorage, telegramNotifier, txManager, rabbitPublisher)
	eventService := service.NewEventService(eventStorage)
	userService := service.NewUserService(userStorage)

	c, err := gocron.NewScheduler()
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("Failed to start scheduler")
		panic(err)
	}
	cleaner := service.NewBookingCleaner(bookingStorage, txManager, c, cfg.Cron, rabbitPublisher)
	err = cleaner.StartWorker(ctx)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("Failed to start worker")
		panic(err)
	}

	consumer := rabbitmq.NewBookingConsumer(rabbitPublisher, telegramNotifier, bookingStorage)

	err = consumer.Start(ctx)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("Failed to start consumer")
		panic(err)
	}

	h := handler.NewHandler(eventService, bookingService, userService)
	rou := router.New(h)
	s := http.Server{
		Addr:    cfg.Server.Addr,
		Handler: rou,
	}
	err = s.ListenAndServe()
	if err != nil {
		zlog.Logger.Fatal().Err(err).Msg("failed to start server")
	}
	zlog.Logger.Info().Msg("successfully started server on " + cfg.Server.Addr)
}

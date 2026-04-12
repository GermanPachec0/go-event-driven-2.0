package service

import (
	"context"
	"errors"
	stdHTTP "net/http"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/ThreeDotsLabs/watermill"
	watermillSQL "github.com/ThreeDotsLabs/watermill-sql/v3/pkg/sql"

	"github.com/ThreeDotsLabs/watermill/components/forwarder"
	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/errgroup"

	"tickets/database"
	"tickets/entities"
	ticketsHttp "tickets/http"
	"tickets/message"
	"tickets/message/command"
	"tickets/message/outbox"

	"tickets/pkg"
)

const outboxTopic = "events_to_forward"

type Service struct {
	watermillRouter *message.Router
	forwarder       *forwarder.Forwarder
	echoRouter      *echo.Echo
}

func New(
	spreadsheetsService ticketsHttp.SpreadsheetsAPI,
	receiptsService entities.ReceiptsService,
	rdb *redis.Client,
	db *sqlx.DB,
	apiClients *clients.Clients,
) Service {
	logger := watermill.NewSlogLogger(nil)
	pub, err := pkg.NewPublisher(rdb, logger)
	if err != nil {
		panic(err)
	}

	pubDecorator := log.CorrelationPublisherDecorator{
		Publisher: pub,
	}

	eventBus, err := message.NewEventBus(pubDecorator, logger)
	if err != nil {
		panic(err)
	}

	commandBus, err := command.NewCommandBus(pubDecorator, logger)
	if err != nil {
		panic(err)
	}
	ticketRepo := database.NewTicketRepository(db)
	showRepo := database.NewShowRepository(db)
	bookRepo := database.NewBookingRepository(db)
	opsBooking := database.NewOpsBookingRepository(db)
	postgresSubscriber := outbox.NewPostgresSubscriber(db.DB, logger)

	router := message.NewWatermillRouter(logger,
		rdb,
		spreadsheetsService,
		receiptsService,
		ticketRepo,
		eventBus,
		postgresSubscriber,
		pub,
		showRepo,
		apiClients,
		opsBooking,
	)

	echoRouter := ticketsHttp.NewHttpRouter(spreadsheetsService,
		receiptsService,
		eventBus,
		ticketRepo,
		showRepo,
		bookRepo,
		commandBus)

	postgresSub, err := watermillSQL.NewSubscriber(
		db,
		watermillSQL.SubscriberConfig{
			SchemaAdapter:    watermillSQL.DefaultPostgreSQLSchema{},
			OffsetsAdapter:   watermillSQL.DefaultPostgreSQLOffsetsAdapter{},
			InitializeSchema: true,
		},
		logger,
	)
	if err != nil {
		panic(err)
	}

	err = postgresSub.SubscribeInitialize(outboxTopic)
	if err != nil {
		panic(err)
	}

	fwd, err := forwarder.NewForwarder(
		postgresSub,
		pub,
		logger,
		forwarder.Config{
			ForwarderTopic: outboxTopic,
		},
	)
	if err != nil {
		panic(err)
	}

	return Service{
		forwarder:       fwd,
		echoRouter:      echoRouter,
		watermillRouter: router,
	}
}

func (s Service) Run(ctx context.Context) error {
	errgrp, ctx := errgroup.WithContext(ctx)

	errgrp.Go(func() error {
		return s.watermillRouter.Start(ctx)
	})

	errgrp.Go(func() error {
		// we don't want to start HTTP server before Watermill router (so service won't be healthy before it's ready)
		<-s.watermillRouter.Running()

		err := s.echoRouter.Start(":8080")

		if err != nil && !errors.Is(err, stdHTTP.ErrServerClosed) {
			return err
		}

		return nil
	})

	errgrp.Go(func() error {
		<-ctx.Done()
		return s.echoRouter.Shutdown(context.Background())
	})

	errgrp.Go(func() error {
		err := s.forwarder.Run(context.Background())
		if err != nil {
			panic(err)
		}

		<-s.forwarder.Running()
		return nil
	})

	return errgrp.Wait()
}

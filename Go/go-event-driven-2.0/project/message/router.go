package message

import (
	"context"
	"tickets/entities"
	"tickets/message/event"
	"tickets/message/middlewares"
	"tickets/message/outbox"
	"time"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"github.com/redis/go-redis/v9"
)

type Router struct {
	router *message.Router
}

func NewWatermillRouter(logger watermill.LoggerAdapter, rdb *redis.Client,
	spreedShetService entities.SpreadsheetsAPI,
	receiptService entities.ReceiptsService,
	ticketRepo entities.TicketRepository,
	eventBus *cqrs.EventBus,
	postgresSubscriber message.Subscriber,
	publisher message.Publisher,
	showRepo entities.ShowRepository,
	apiClients *clients.Clients,
) *Router {

	router := message.NewDefaultRouter(logger)
	router.AddMiddleware(middlewares.SetCorrelationIDMiddleware)
	router.AddMiddleware(middlewares.LogMessaggesMiddleware)
	router.AddMiddleware(middlewares.HandleErrorMiddleware)
	router.AddMiddleware(middlewares.HandleInvalidMessageType)
	router.AddMiddleware(middlewares.FixInvalidCurrencyField)

	outbox.AddForwarderHandler(postgresSubscriber, publisher, router, logger)

	router.AddMiddleware(middleware.Retry{
		MaxRetries:      10,
		InitialInterval: time.Millisecond * 100,
		MaxInterval:     time.Second,
		Multiplier:      2,
		Logger:          logger,
	}.Middleware)

	eventProcessor, err := NewEventProcessor(router, rdb, logger)
	if err != nil {
		panic(err)
	}
	handler := event.NewHandler(spreedShetService, receiptService, ticketRepo, eventBus, showRepo, apiClients)

	err = eventProcessor.AddHandlers(
		cqrs.NewEventHandler(
			"IssueReceipt",
			handler.IssueReceipt,
		),
		cqrs.NewEventHandler(
			"RemoveTicket",
			handler.RemoveTicket,
		),
		cqrs.NewEventHandler(
			"PrintTicket",
			handler.PrintTicket,
		),
		cqrs.NewEventHandler(
			"append-to-tracker",
			handler.AppendToTracker,
		),
		cqrs.NewEventHandler(
			"ticket-store",
			handler.StoreTicket,
		),
		cqrs.NewEventHandler(
			"cancel-ticket",
			handler.CancelTicket,
		),
		cqrs.NewEventHandler(
			"BookingMade",
			handler.BookingMade,
		),
	)

	if err != nil {
		panic(err)
	}

	return &Router{
		router: router,
	}
}

func (r Router) Start(ctx context.Context) error {
	return r.router.Run(ctx)
}

func (r Router) Running() chan struct{} {
	return r.router.Running()
}

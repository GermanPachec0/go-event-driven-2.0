package http

import (
	"context"
	"tickets/entities"

	"github.com/ThreeDotsLabs/watermill/components/cqrs"
)

type SpreadsheetsAPI interface {
	AppendRow(ctx context.Context, sheetName string, row []string) error
}

type TicketRepository interface {
	Get(ctx context.Context) ([]entities.Ticket, error)
}

type ShowRepository interface {
	Create(show entities.Show) error
}

type BookingRepository interface {
	Create(ctx context.Context, show entities.BookingMade) error
}

type Handler struct {
	spreadsheetsAPI SpreadsheetsAPI
	ticketRepo      TicketRepository
	receiptsService entities.ReceiptsService
	eventBus        *cqrs.EventBus
	showRepo        ShowRepository
	bookinRepo      BookingRepository
	commandBus      *cqrs.CommandBus
}

package event

import (
	"context"
	"log/slog"
	"tickets/entities"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func (h Handler) StoreTicket(ctx context.Context, event *entities.TicketBookingConfirmed) error {
	slog.Info("Storing ticket into db")
	uuid, _ := uuid.Parse(event.TicketID)
	decimalAmount, _ := decimal.NewFromString(event.Price.Amount)
	return h.ticketRepository.Create(entities.Ticket{
		TicketId:      uuid,
		PriceAmount:   decimalAmount,
		PriceCurrency: event.Price.Currency,
		CustomerEmail: event.CustomerEmail,
	})
}

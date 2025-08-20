package event

import (
	"context"
	"log/slog"
	"tickets/entities"
)

func (h Handler) CancelTicket(ctx context.Context, event *entities.TicketBookingCanceled) error {
	slog.Info("Appending ticket to the tracker")
	sendToSheet := []string{event.TicketID, event.CustomerEmail, event.Price.Amount, event.Price.Currency}
	err := h.spreadsheetsAPI.AppendRow(ctx, "tickets-to-refund", sendToSheet)
	if err != nil {
		return err
	}

	return nil
}

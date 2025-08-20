package event

import (
	"context"
	"log/slog"
	"tickets/entities"
)

func (h Handler) PrintTicket(ctx context.Context, event *entities.TicketBookingConfirmed) error {
	slog.Info("Priting Ticket")
	fileID := event.TicketID + "-ticket.html"
	fileContent := event.TicketID + " " + event.Price.Amount + " " + event.Price.Currency
	err := h.receiptsService.PutFilesFileIdContentWithTextBodyWithResponse(ctx, fileID, fileContent)
	if err != nil {
		return err
	}

	return h.eventBus.Publish(ctx, entities.TicketPrinted{
		Header:   event.Header,
		TicketID: event.TicketID,
		FileName: fileID,
	})
}

package event

import (
	"context"
	"log/slog"
	"tickets/entities"
)

func (h Handler) RemoveTicket(ctx context.Context, event *entities.TicketBookingCanceled) error {
	slog.Info("Deleting ticket")
	err := h.ticketRepository.Delete(event.TicketID)
	if err != nil {
		return err
	}
	return nil
}

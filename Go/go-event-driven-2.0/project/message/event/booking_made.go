package event

import (
	"context"
	"fmt"
	"log/slog"
	"tickets/entities"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients/dead_nation"
	"github.com/google/uuid"
)

func (h Handler) BookingMade(ctx context.Context, event *entities.BookingMade) error {
	slog.Info("Booking Made")
	show, err := h.showRepo.ShowByID(ctx, event.ShowID)
	if err != nil {
		return err
	}

	deadNatioId, err := uuid.Parse(show.DeadNationID)
	if err != nil {
		return err
	}

	bookingId, err := uuid.Parse(event.BookingID)
	if err != nil {
		return err
	}
	resp, err := h.apiClients.DeadNation.PostTicketBookingWithResponse(
		ctx,
		dead_nation.PostTicketBookingRequest{
			BookingId:       bookingId,
			EventId:         deadNatioId,
			NumberOfTickets: event.NumberOfTickets,
			CustomerAddress: event.CustomerEmail,
		},
	)
	if err != nil {
		return err
	}

	if resp.StatusCode() != 200 {
		return fmt.Errorf("error in request %s", resp.Body)
	}

	return nil
}

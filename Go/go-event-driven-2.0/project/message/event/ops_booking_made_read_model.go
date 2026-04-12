package event

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"tickets/entities"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/google/uuid"
)

type OpsBookingReadModel struct {
	bookingMadeRepository entities.OpsBookingRepository
}

func NewOpsBookingReadModel(bookingMadeRepository entities.OpsBookingRepository) OpsBookingReadModel {
	return OpsBookingReadModel{
		bookingMadeRepository: bookingMadeRepository,
	}
}

func (r OpsBookingReadModel) OnBookingMade(ctx context.Context, event *entities.BookingMade) error {
	log.FromContext(ctx).Info("Creating ops booking read model")
	bookingID := uuid.MustParse(event.BookingID)
	readModel := entities.OpsBooking{
		BookingID:  bookingID,
		BookedAt:   event.Header.PublishedAt,
		LastUpdate: event.Header.PublishedAt,
		Tickets:    nil,
	}

	err := r.createReadModel(ctx, readModel)
	if err != nil {
		return fmt.Errorf("could not create read model: %w", err)
	}

	return nil
}

func (r OpsBookingReadModel) OnTicketBookingConfirmed(ctx context.Context, event *entities.TicketBookingConfirmed) error {
	return r.updateReadModelByBookingID(
		ctx,
		event.BookingID,
		func(rm entities.OpsBooking) (entities.OpsBooking, error) {
			ticket, ok := rm.Tickets[event.TicketID]
			if !ok {
				// we use the zero-value of OpsTicket
				log.FromContext(ctx).
					With("ticket_id", event.TicketID).
					Debug("Creating ticket read model for ticket %s")
			}

			if rm.Tickets == nil {
				rm.Tickets = make(map[string]entities.OpsTicket)
			}

			ticket.PriceAmount = event.Price.Amount
			ticket.PriceCurrency = event.Price.Currency
			ticket.CustomerEmail = event.CustomerEmail
			ticket.Status = "confirmed"

			rm.Tickets[event.TicketID] = ticket
			rm.LastUpdate = event.Header.PublishedAt

			return rm, nil
		},
	)
}

func (r OpsBookingReadModel) OnTicketReceiptIssued(ctx context.Context, event *entities.TicketReceiptIssued) error {
	return r.updateReadModelByTicketID(
		ctx,
		event.TicketID,
		func(rm entities.OpsBooking) (entities.OpsBooking, error) {
			ticket, ok := rm.Tickets[event.TicketID]

			if !ok {
				// we use the zero-value of OpsTicket
				log.FromContext(ctx).
					With("ticket_id", event.TicketID).
					Debug("Creating ticket read model for ticket %s")
			}

			ticket.ReceiptIssuedAt = event.IssuedAt
			ticket.ReceiptNumber = event.ReceiptNumber
			rm.Tickets[event.TicketID] = ticket
			rm.LastUpdate = event.Header.PublishedAt

			return rm, nil
		},
	)
}

func (r OpsBookingReadModel) OnTicketPrinted(ctx context.Context, event *entities.TicketPrinted) error {
	return r.updateReadModelByTicketID(
		ctx,
		event.TicketID,
		func(rm entities.OpsBooking) (entities.OpsBooking, error) {
			ticket, ok := rm.Tickets[event.TicketID]

			if !ok {
				// we use the zero-value of OpsTicket
				log.FromContext(ctx).
					With("ticket_id", event.TicketID).
					Debug("Creating ticket read model for ticket %s")
			}

			ticket.PrintedAt = event.Header.PublishedAt
			ticket.PrintedFileName = event.FileName
			rm.Tickets[event.TicketID] = ticket
			rm.LastUpdate = event.Header.PublishedAt

			return rm, nil
		},
	)
}
func (r OpsBookingReadModel) OnTicketRefunded(ctx context.Context, event *entities.TicketRefunded) error {
	return r.updateReadModelByTicketID(
		ctx,
		event.TicketID,
		func(rm entities.OpsBooking) (entities.OpsBooking, error) {
			ticket, ok := rm.Tickets[event.TicketID]

			if !ok {
				// we use the zero-value of OpsTicket
				log.FromContext(ctx).
					With("ticket_id", event.TicketID).
					Debug("Creating ticket read model for ticket %s")
			}

			ticket.Status = "refunded"
			rm.Tickets[event.TicketID] = ticket

			return rm, nil
		})
}

func (r OpsBookingReadModel) updateReadModelByTicketID(ctx context.Context, d string, f func(rm entities.OpsBooking) (entities.OpsBooking, error)) error {
	ticketID := uuid.MustParse(d)
	opsBooking, err := r.bookingMadeRepository.GetByTicketID(ctx, ticketID)
	if errors.Is(err, sql.ErrNoRows) {
		// events arrived out of order - it should spin until the read model is created
		return fmt.Errorf("read model for ticket %s not exist yet", ticketID)
	} else if err != nil {
		return fmt.Errorf("could not find read model: %w", err)
	}
	updatedOpsBooking, err := f(*opsBooking)
	if err != nil {
		return fmt.Errorf("could not update ops booking with ticket ID %s: %w", ticketID, err)
	}

	err = r.bookingMadeRepository.Update(ctx, updatedOpsBooking)
	if err != nil {
		return fmt.Errorf("could not save updated ops booking with ticket ID %s: %w", ticketID, err)
	}

	return nil
}

func (r OpsBookingReadModel) updateReadModelByBookingID(ctx context.Context, d string, f func(rm entities.OpsBooking) (entities.OpsBooking, error)) error {
	bookingID := uuid.MustParse(d)
	opsBooking, err := r.bookingMadeRepository.GetByID(ctx, bookingID)
	if errors.Is(err, sql.ErrNoRows) {
		// events arrived out of order - it should spin until the read model is created
		return fmt.Errorf("read model for booking %s not exist yet", bookingID)
	} else if err != nil {
		return fmt.Errorf("could not find read model: %w", err)
	}
	updatedOpsBooking, err := f(*opsBooking)
	if err != nil {
		return fmt.Errorf("could not update ops booking with ID %s: %w", bookingID, err)
	}

	err = r.bookingMadeRepository.Update(ctx, updatedOpsBooking)
	if err != nil {
		return fmt.Errorf("could not save updated ops booking with ID %s: %w", bookingID, err)
	}

	return nil
}

func (r OpsBookingReadModel) createReadModel(context context.Context, opsBookingModel entities.OpsBooking) error {
	err := r.bookingMadeRepository.Create(context, opsBookingModel)
	if err != nil {
		return fmt.Errorf("could not create ops booking read model: %w", err)

	}
	return nil
}

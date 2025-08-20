package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"tickets/entities"
	"tickets/message"
	"tickets/message/outbox"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

type BookingRepo struct {
	db *sqlx.DB
}

func NewBookingRepository(db *sqlx.DB) *BookingRepo {
	return &BookingRepo{
		db: db,
	}
}

func (tr *BookingRepo) Create(ctx context.Context, booking entities.BookingMade) error {

	return updateInTx(
		ctx,
		tr.db,
		sql.LevelDefault,
		func(ctx context.Context, tx *sqlx.Tx) error {
			availableSeats := 0
			err := tx.GetContext(ctx, &availableSeats, `
				SELECT
					number_of_tickets AS available_seats
				FROM
					shows
				WHERE
					show_id = $1
			`, booking.ShowID)

			if err != nil {
				return err
			}
			alreadyBookedSeats := 0
			err = tx.GetContext(ctx, &alreadyBookedSeats, `
				SELECT
					COALESCE(SUM(number_of_tickets), 0) AS already_booked_seats
				FROM
					bookings
				WHERE
					show_id = $1
			`, booking.ShowID)

			if err != nil {
				return err
			}

			if availableSeats-alreadyBookedSeats < booking.NumberOfTickets {

				return echo.NewHTTPError(http.StatusBadRequest, "not enough seats available")
			}
			query := `
			INSERT INTO bookings (booking_id, show_id, number_of_tickets, customer_email)
			VALUES (:booking_id, :show_id, :number_of_tickets, :customer_email)
			ON CONFLICT (booking_id) DO NOTHING
		`

			_, err = tr.db.NamedExec(query, map[string]interface{}{
				"booking_id":        booking.BookingID,
				"show_id":           booking.ShowID,
				"number_of_tickets": booking.NumberOfTickets,
				"customer_email":    booking.CustomerEmail,
			})

			outboxPublisher, err := outbox.NewPublisherForDb(ctx, tx)
			if err != nil {
				return fmt.Errorf("could not create event bus: %w", err)
			}
			bus, err := message.NewEventBus(outboxPublisher, watermill.NewSlogLogger(&slog.Logger{}))
			if err != nil {
				return err
			}

			return bus.Publish(ctx, entities.BookingMade{
				Header:          entities.NewEventHeader(booking.Header.IdempotencyKey),
				BookingID:       booking.BookingID,
				ShowID:          booking.ShowID,
				NumberOfTickets: booking.NumberOfTickets,
				CustomerEmail:   booking.CustomerEmail,
			})

		},
	)

}

func (tr *BookingRepo) Delete(ticketId string) error {
	query := `
		DELETE FROM tickets WHERE ticket_id = :ticket_id
	`

	_, err := tr.db.NamedExec(query, map[string]interface{}{
		"ticket_id": ticketId,
	})

	return err
}

func (tr *BookingRepo) Get(ctx context.Context) ([]entities.Ticket, error) {
	query := `SELECT * FROM tickets`

	var tickets []entities.Ticket
	err := tr.db.SelectContext(ctx, &tickets, query)
	if err != nil {
		return nil, err
	}

	return tickets, nil
}

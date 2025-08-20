package database

import (
	"context"
	"tickets/entities"

	"github.com/jmoiron/sqlx"
)

type TicketRepo struct {
	db *sqlx.DB
}

func NewTicketRepository(db *sqlx.DB) *TicketRepo {
	return &TicketRepo{
		db: db,
	}
}

func (tr *TicketRepo) Create(ticket entities.Ticket) error {
	query := `
		INSERT INTO tickets (ticket_id, price_amount, price_currency, customer_email)
		VALUES (:ticket_id, :price_amount, :price_currency, :customer_email)
		ON CONFLICT (ticket_id) DO NOTHING
	`

	_, err := tr.db.NamedExec(query, map[string]interface{}{
		"ticket_id":      ticket.TicketId,
		"price_amount":   ticket.PriceAmount,
		"price_currency": ticket.PriceCurrency,
		"customer_email": ticket.CustomerEmail,
	})

	return err
}

func (tr *TicketRepo) Delete(ticketId string) error {
	query := `
		DELETE FROM tickets WHERE ticket_id = :ticket_id
	`

	_, err := tr.db.NamedExec(query, map[string]interface{}{
		"ticket_id": ticketId,
	})

	return err
}

func (tr *TicketRepo) Get(ctx context.Context) ([]entities.Ticket, error) {
	query := `SELECT * FROM tickets`

	var tickets []entities.Ticket
	err := tr.db.SelectContext(ctx, &tickets, query)
	if err != nil {
		return nil, err
	}

	return tickets, nil
}

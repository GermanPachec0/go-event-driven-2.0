package entities

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type TicketRepository interface {
	Create(ticket Ticket) error
	Delete(ticket string) error
}

type Ticket struct {
	TicketId      uuid.UUID       `db:"ticket_id"`
	PriceAmount   decimal.Decimal `db:"price_amount"`
	PriceCurrency string          `db:"price_currency"`
	CustomerEmail string          `db:"customer_email"`
}

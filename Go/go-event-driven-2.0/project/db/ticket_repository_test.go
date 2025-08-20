package db_test

import (
	"context"
	"testing"
	"tickets/database"
	"tickets/entities"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestDuplicatedTicket(t *testing.T) {
	db := getDb()
	database.InitializeSchema(db)
	ticketRepo := database.NewTicketRepository(db)

	id, _ := uuid.NewUUID()
	price := decimal.NewFromFloat(100)
	ticket := entities.Ticket{
		TicketId:      id,
		PriceAmount:   price,
		PriceCurrency: "usd",
		CustomerEmail: "pepe@gmail.com",
	}

	err := ticketRepo.Create(ticket)
	assert.NoError(t, err)
	err = ticketRepo.Create(ticket)
	assert.NoError(t, err)

	tickets, err := ticketRepo.Get(context.Background())
	assert.NoError(t, err)
	assert.Len(t, tickets, 1)
}

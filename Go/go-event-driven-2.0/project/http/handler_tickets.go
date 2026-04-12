package http

import (
	"log/slog"
	"net/http"
	"tickets/entities"

	"github.com/labstack/echo/v4"
)

type TicketsStatusRequest struct {
	Tickets []TicketStatusRequest `json:"tickets"`
}

type TicketStatusRequest struct {
	TicketID      string         `json:"ticket_id"`
	Status        string         `json:"status"`
	Price         entities.Money `json:"price"`
	CustomerEmail string         `json:"customer_email"`
	BookingId     string         `json:"booking_id"`
}

func (h Handler) PostTicketsStatus(c echo.Context) error {
	var request TicketsStatusRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}

	idempotency := c.Request().Header.Get("Idempotency-Key")
	if idempotency == "" {
		return c.NoContent(http.StatusBadRequest)
	}
	for _, ticket := range request.Tickets {
		idempotency := c.Request().Header.Get("Idempotency-Key") + ticket.TicketID

		switch ticket.Status {
		case "canceled":
			err = h.eventBus.Publish(c.Request().Context(), entities.TicketBookingCanceled{
				Header:        entities.NewEventHeader(idempotency),
				TicketID:      ticket.TicketID,
				Price:         ticket.Price,
				CustomerEmail: ticket.CustomerEmail,
			})
			if err != nil {
				return err
			}
		case "confirmed":
			err = h.eventBus.Publish(c.Request().Context(), entities.TicketBookingConfirmed{
				Header:        entities.NewEventHeader(idempotency),
				TicketID:      ticket.TicketID,
				Price:         ticket.Price,
				CustomerEmail: ticket.CustomerEmail,
				BookingID:     ticket.BookingId,
			})
			if err != nil {
				return err
			}
		default:
			slog.Info("status not found")
		}

	}

	return c.NoContent(http.StatusOK)
}

func (h Handler) GetTickets(c echo.Context) error {

	tickets, err := h.ticketRepo.Get(c.Request().Context())
	if err != nil {
		return nil
	}
	var ticketResp []TicketStatusRequest
	for _, t := range tickets {
		ticketResp = append(ticketResp, TicketStatusRequest{
			TicketID:      t.TicketId.String(),
			CustomerEmail: t.CustomerEmail,
			Price: entities.Money{
				Amount:   t.PriceAmount.StringFixedBank(2),
				Currency: t.PriceCurrency,
			},
		})
	}

	return c.JSON(200, ticketResp)
}

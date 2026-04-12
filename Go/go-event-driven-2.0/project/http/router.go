package http

import (
	"net/http"
	"tickets/entities"

	libHttp "github.com/ThreeDotsLabs/go-event-driven/v2/common/http"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/labstack/echo/v4"
)

func NewHttpRouter(
	spreadsheetsAPI SpreadsheetsAPI,
	receiptsService entities.ReceiptsService,
	eventBus *cqrs.EventBus,
	ticketRepo TicketRepository,
	showRepo ShowRepository,
	bookRepo BookingRepository,
	commandBus *cqrs.CommandBus,
) *echo.Echo {
	e := libHttp.NewEcho()

	handler := Handler{
		spreadsheetsAPI: spreadsheetsAPI,
		receiptsService: receiptsService,
		eventBus:        eventBus,
		ticketRepo:      ticketRepo,
		showRepo:        showRepo,
		bookinRepo:      bookRepo,
		commandBus:      commandBus,
	}

	e.POST("/tickets-status", handler.PostTicketsStatus)
	e.POST("/book-tickets", handler.PostBooking)
	e.POST("/shows", handler.PostShows)
	e.PUT("/ticket-refund/:ticket_id", handler.PutTicketRefund)

	e.GET("/tickets", handler.GetTickets)

	e.GET("/health", func(c echo.Context) error {

		return c.String(http.StatusOK, "ok")
	})
	return e
}

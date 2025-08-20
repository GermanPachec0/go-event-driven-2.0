package event

import (
	"tickets/entities"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
)

type Handler struct {
	spreadsheetsAPI  entities.SpreadsheetsAPI
	receiptsService  entities.ReceiptsService
	ticketRepository entities.TicketRepository
	eventBus         *cqrs.EventBus
	showRepo         entities.ShowRepository
	apiClients       *clients.Clients
}

func NewHandler(spreadsheetsAPI entities.SpreadsheetsAPI,
	receiptsService entities.ReceiptsService,
	ticketRepo entities.TicketRepository,
	eventBus *cqrs.EventBus,
	showRepo entities.ShowRepository,
	apiClients *clients.Clients) Handler {
	return Handler{
		spreadsheetsAPI:  spreadsheetsAPI,
		receiptsService:  receiptsService,
		ticketRepository: ticketRepo,
		eventBus:         eventBus,
		showRepo:         showRepo,
		apiClients:       apiClients,
	}
}

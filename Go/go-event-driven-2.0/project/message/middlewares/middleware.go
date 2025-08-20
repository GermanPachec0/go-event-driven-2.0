package middlewares

import (
	"encoding/json"
	"log/slog"
	"tickets/entities"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/lithammer/shortuuid"
)

func LogMessaggesMiddleware(next message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) ([]*message.Message, error) {
		ctx := msg.Context()
		corrId := log.CorrelationIDFromContext(ctx)
		logger := slog.With(
			"message_id", msg.UUID,
			"payload", string(msg.Payload),
			"metadata", msg.Metadata,
			"correlation_id", corrId,
		)

		logger.Info("Handling a message")

		return next(msg)
	}
}
func HandleErrorMiddleware(next message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) (msgs []*message.Message, err error) {
		defer func() {
			if err != nil {
				slog.With(
					"error", err.Error(),
					"message_id", msg.UUID,
				).Info("Error while handling a message")
			}
		}()

		return next(msg)
	}
}

func HandleInvalidMessageType(next message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) (msgs []*message.Message, err error) {
		if msg.UUID == "2beaf5bc-d5e4-4653-b075-2b36bbf28949" {
			return []*message.Message{}, nil
		}
		if msg.Metadata.Get("type") == "TicketBooking" {
			slog.Error("Invalid message type")
			return []*message.Message{}, nil
		}
		return next(msg)
	}
}

// TODO: REMOVE AFTER FIX
func FixInvalidCurrencyField(next message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) (msgs []*message.Message, err error) {

		if msg.Metadata.Get("type") == "TicketBookingConfirmed" {
			var ticketBookingConfirmed entities.TicketBookingConfirmed
			err := json.Unmarshal(msg.Payload, &ticketBookingConfirmed)
			if err != nil {
				return nil, err
			}
			if ticketBookingConfirmed.Price.Currency == "" {
				ticketBookingConfirmed.Price.Currency = "USD"
			}
			payload, err := json.Marshal(ticketBookingConfirmed)
			if err != nil {
				return nil, err
			}
			msg = message.NewMessage(msg.UUID, payload)

		}
		return next(msg)
	}
}

func SetCorrelationIDMiddleware(next message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) ([]*message.Message, error) {
		ctx := msg.Context()
		reqCorrelationID := msg.Metadata.Get("correlation_id")
		if reqCorrelationID == "" {
			reqCorrelationID = shortuuid.New()
		}
		ctx = log.ContextWithCorrelationID(ctx, reqCorrelationID)
		msg.SetContext(ctx)
		return next(msg)
	}
}

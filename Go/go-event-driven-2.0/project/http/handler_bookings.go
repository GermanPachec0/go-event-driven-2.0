package http

import (
	"net/http"
	"tickets/entities"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h Handler) PostBooking(c echo.Context) error {
	var request entities.BookingMade
	err := c.Bind(&request)
	if err != nil {
		return err
	}
	if request.BookingID == "" {
		request.BookingID = uuid.NewString()
	}
	request.Header = entities.NewEventHeader(uuid.NewString())
	err = h.bookinRepo.Create(c.Request().Context(), request)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{"booking_id": request.BookingID})
}

package http

import (
	"net/http"
	"tickets/entities"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h Handler) PostShows(c echo.Context) error {
	var request entities.Show
	err := c.Bind(&request)
	if err != nil {
		return err
	}
	request.ShowID = uuid.NewString()
	err = h.showRepo.Create(request)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{"show_id": request.ShowID})
}

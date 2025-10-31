package bookctrl

import (
	"net/http"

	booksvc "library/service/book"

	"github.com/labstack/echo/v4"
)

type Controller struct{ Svc booksvc.Service }

// GET /books?genre=2 (JWT)
func (c *Controller) List(ctx echo.Context) error {
	genre := ctx.QueryParam("genre")
	rows, err := c.Svc.List(genre)
	if err != nil {
		ctx.Logger().Errorf("book list: %v", err)
		return ctx.JSON(http.StatusInternalServerError, echo.Map{"message": "failed to list books"})
	}
	return ctx.JSON(http.StatusOK, rows)
}

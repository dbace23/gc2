package adminctrl

import (
	"net/http"

	adminsvc "library/service/admin"

	"github.com/labstack/echo/v4"
)

type Controller struct{ Svc adminsvc.Service }

// GET /admin/authors
func (c *Controller) Authors(ctx echo.Context) error {
	rows, err := c.Svc.Authors()
	if err != nil {
		ctx.Logger().Errorf("admin authors: %v", err)
		return ctx.JSON(http.StatusInternalServerError, echo.Map{"message": "failed to aggregate authors"})
	}
	return ctx.JSON(http.StatusOK, rows)
}

// GET /admin/genres
func (c *Controller) Genres(ctx echo.Context) error {
	rows, err := c.Svc.Genres()
	if err != nil {
		ctx.Logger().Errorf("admin genres: %v", err)
		return ctx.JSON(http.StatusInternalServerError, echo.Map{"message": "failed to aggregate genres"})
	}
	return ctx.JSON(http.StatusOK, rows)
}

// GET /admin/users
func (c *Controller) TopUsers(ctx echo.Context) error {
	rows, err := c.Svc.TopUsers()
	if err != nil {
		ctx.Logger().Errorf("admin users: %v", err)
		return ctx.JSON(http.StatusInternalServerError, echo.Map{"message": "failed to aggregate users"})
	}
	return ctx.JSON(http.StatusOK, rows)
}

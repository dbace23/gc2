package loanctrl

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"library/app/httpServer/validation"
	"library/model"
	loansvc "library/service/loan"
)

type Controller struct{ Svc loansvc.Service }

// POST /loans (JWT)
func (c *Controller) Create(ctx echo.Context) error {
	uidAny := ctx.Get("user_id")
	uid, ok := uidAny.(uint)
	if !ok {
		ctx.Logger().Error("user_id missing in context")
		return ctx.JSON(http.StatusUnauthorized, echo.Map{"message": "unauthenticated"})
	}

	var req model.LoanCreateRequest
	if err := ctx.Bind(&req); err != nil {
		ctx.Logger().Errorf("bind loan: %v", err)
		return ctx.JSON(http.StatusBadRequest, echo.Map{"message": "invalid body"})
	}
	if err := validation.Validate.Struct(req); err != nil {
		ctx.Logger().Warnf("validate loan: %v", err)
		return ctx.JSON(http.StatusUnprocessableEntity, echo.Map{
			"message": "validation error",
			"errors":  err.Error(),
		})
	}

	resp, err := c.Svc.Create(uid, req)
	if err != nil {
		ctx.Logger().Warnf("create loan: %v", err)
		return ctx.JSON(http.StatusBadRequest, echo.Map{"message": err.Error()})
	}
	return ctx.JSON(http.StatusCreated, resp)
}

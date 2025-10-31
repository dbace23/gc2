package userctrl

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"library/app/httpServer/validation"
	"library/model"
	userrepo "library/repository/user"
	usersvc "library/service/user"
)

type Controller struct {
	Svc         usersvc.Service
	UserRepo    userrepo.Repo
	JWTSecret   string
	JWTTTLHours int
}

// POST /users/register
func (c *Controller) Register(ctx echo.Context) error {
	var req model.RegisterRequest
	if err := ctx.Bind(&req); err != nil {
		ctx.Logger().Errorf("bind register: %v", err)
		return ctx.JSON(http.StatusBadRequest, echo.Map{"message": "invalid body"})
	}
	if err := validation.Validate.Struct(req); err != nil {
		ctx.Logger().Warnf("validate register: %v", err)
		return ctx.JSON(http.StatusUnprocessableEntity, echo.Map{
			"message": "validation error",
			"errors":  err.Error(),
		})
	}

	resp, err := c.Svc.Register(req)
	if err != nil {
		ctx.Logger().Errorf("service register: %v", err)
		// kemungkinan duplicate email -> 409
		return ctx.JSON(http.StatusConflict, echo.Map{"message": err.Error()})
	}
	return ctx.JSON(http.StatusCreated, resp)
}

// POST /users/login
func (c *Controller) Login(ctx echo.Context) error {
	var req model.LoginRequest
	if err := ctx.Bind(&req); err != nil {
		ctx.Logger().Errorf("bind login: %v", err)
		return ctx.JSON(http.StatusBadRequest, echo.Map{"message": "invalid body"})
	}
	if err := validation.Validate.Struct(req); err != nil {
		ctx.Logger().Warnf("validate login: %v", err)
		return ctx.JSON(http.StatusUnprocessableEntity, echo.Map{
			"message": "validation error",
			"errors":  err.Error(),
		})
	}

	resp, err := c.Svc.Login(req, c.JWTSecret, c.JWTTTLHours)
	if err != nil {
		ctx.Logger().Warnf("login failed: %v", err)
		return ctx.JSON(http.StatusUnauthorized, echo.Map{"message": "invalid credentials"})
	}
	return ctx.JSON(http.StatusOK, resp)
}

// GET /users/me (JWT)
func (c *Controller) Me(ctx echo.Context) error {
	uidAny := ctx.Get("user_id")
	uid, ok := uidAny.(uint)
	if !ok {
		ctx.Logger().Error("user_id missing in context")
		return ctx.JSON(http.StatusUnauthorized, echo.Map{"message": "unauthenticated"})
	}

	u, loans, err := c.Svc.Me(uid, "user", c.UserRepo)
	if err != nil {
		ctx.Logger().Errorf("service me: %v", err)
		return ctx.JSON(http.StatusInternalServerError, echo.Map{"message": "failed to get profile"})
	}
	return ctx.JSON(http.StatusOK, echo.Map{
		"user":  u,
		"loans": loans,
	})
}

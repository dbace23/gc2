package common

import (
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v4"
	"github.com/labstack/echo/v4"
)

type Middleware struct {
	JWTSecret []byte
}

func (m *Middleware) JWT() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			auth := c.Request().Header.Get("Authorization")
			if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
				return c.JSON(http.StatusUnauthorized, echo.Map{"message": "missing or invalid token"})
			}
			tokenStr := strings.TrimPrefix(auth, "Bearer ")
			t, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) { return m.JWTSecret, nil })
			if err != nil || !t.Valid {
				c.Logger().Warnf("jwt parse: %v", err)
				return c.JSON(http.StatusUnauthorized, echo.Map{"message": "invalid token"})
			}
			claims, ok := t.Claims.(jwt.MapClaims)
			if !ok {
				return c.JSON(http.StatusUnauthorized, echo.Map{"message": "invalid token claims"})
			}
			// NOTE: type cast from float64 to uint (HS256 typical)
			if sub, ok := claims["sub"].(float64); ok {
				c.Set("user_id", uint(sub))
			}
			if role, ok := claims["role"].(string); ok {
				c.Set("role", role)
			}
			return next(c)
		}
	}
}

func (m *Middleware) AdminOnly() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if c.Get("role") != "admin" {
				return c.JSON(http.StatusForbidden, echo.Map{"message": "forbidden"})
			}
			return next(c)
		}
	}
}

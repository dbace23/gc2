package router

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"library/app/httpServer/common" // JWTAuth, AdminOnly
	adminctrl "library/app/httpServer/controller/admin"
	bookctrl "library/app/httpServer/controller/book"
	loanctrl "library/app/httpServer/controller/loan"
	userctrl "library/app/httpServer/controller/user"

	adminrepo "library/repository/admin"
	bookrepo "library/repository/book"
	loanrepo "library/repository/loan"
	userrepo "library/repository/user"

	adminsvc "library/service/admin"
	booksvc "library/service/book"
	loansvc "library/service/loan"
	usersvc "library/service/user"

	"gorm.io/gorm"
)

type Deps struct {
	DB          *gorm.DB
	JWTSecret   string
	JWTTTLHours int
}

func New(d Deps) *echo.Echo {
	// ----- Repositories
	ur := userrepo.New(d.DB)
	br := bookrepo.New(d.DB)
	lr := loanrepo.New(d.DB)
	ar := adminrepo.New(d.DB)

	// ----- Services
	us := usersvc.New(ur)
	bs := booksvc.New(br)
	ls := loansvc.New(lr)
	as := adminsvc.New(ar)

	// ----- Controllers
	uc := &userctrl.Controller{
		Svc:         us,
		UserRepo:    ur,
		JWTSecret:   d.JWTSecret,
		JWTTTLHours: d.JWTTTLHours,
	}
	bc := &bookctrl.Controller{Svc: bs}
	lc := &loanctrl.Controller{Svc: ls}
	ac := &adminctrl.Controller{Svc: as}

	// ----- Echo instance + middlewares
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.Pre(middleware.RemoveTrailingSlash())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	e.Use(middleware.Logger())

	// Health & Swagger
	e.GET("/ping", func(c echo.Context) error {
		return c.JSON(http.StatusOK, echo.Map{"message": "pong"})
	})

	// JWT
	jwtMW := common.JWTAuth(d.JWTSecret)

	// ----- Routes

	// Public
	e.POST("/users/register", uc.Register)
	e.POST("/users/login", uc.Login)

	// Authenticated
	api := e.Group("")
	api.Use(jwtMW)
	api.GET("/users/me", uc.Me)
	api.GET("/books", bc.List)
	api.POST("/loans", lc.Create)

	// Admin-only
	admin := api.Group("/admin", common.AdminOnly())
	admin.GET("/authors", ac.Authors)
	admin.GET("/genres", ac.Genres)
	admin.GET("/users", ac.TopUsers)

	return e
}

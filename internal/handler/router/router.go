package router

import (
	"eventBooker/internal/handler"
	"net/http"

	"github.com/wb-go/wbf/ginext"
)

func New(handler *handler.Handler) *ginext.Engine {
	e := ginext.New("")
	e.Use(ginext.Recovery(), ginext.Logger())

	api := e.Group("/api")
	{
		events := api.Group("/events")
		{
			events.POST("", handler.CreateEvent)
			events.GET("", handler.GetEvents)
			events.GET("/:id", handler.GetEventByID)

			events.POST("/:id/book", handler.CreateBooking)
		}

		users := api.Group("/users")
		{
			users.POST("", handler.CreateUser)
			users.GET("/:id", handler.GetUserByID)
		}

		bookings := api.Group("/bookings")
		{
			bookings.POST("/:id/confirm", handler.ConfirmBooking)
		}
	}

	e.NoRoute(func(c *ginext.Context) {
		switch c.Request.URL.Path {
		case "/":
			http.ServeFile(c.Writer, c.Request, "./web/index.html")
		case "/user":
			http.ServeFile(c.Writer, c.Request, "./web/user.html")
		case "/admin":
			http.ServeFile(c.Writer, c.Request, "./web/admin.html")
		default:
			c.Status(http.StatusNotFound)
		}
	})

	return e
}

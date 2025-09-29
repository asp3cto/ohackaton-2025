package server

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/database"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/images"
)

type Server struct {
	*echo.Echo
	db  *database.Database
	img *images.Client
}

func New(db *database.Database, imgClient *images.Client) *Server {
	return &Server{
		Echo: echo.New(),
		db:   db,
		img:  imgClient,
	}
}

func (s *Server) Setup() {
	s.HideBanner = true
	s.HidePort = true

	s.Use(middleware.Recover())
	s.Use(Logger())

	s.Pre(middleware.RemoveTrailingSlash())

	api := s.Group("/api/v1")

	api.GET("/health", func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	// TODO: use auth
	hotels := api.Group("/hotels")
	hotels.GET("", s.Hotels)
	hotels.GET("/:id", s.Hotel)
	hotels.GET("/:id/img", s.HotelImage)
	hotels.POST("", s.CreateHotel)
	hotels.POST("/:id/img", s.UploadHotelImage)
	hotels.DELETE("/:id", s.DeleteHotel)

	ratings := api.Group("/ratings")
	ratings.GET("", s.HotelRatings)
	ratings.POST("/:id/ban", s.BanRating)
	ratings.POST("", s.CreateRating)

}

func (s *Server) Start(address string) error {
	return s.Echo.Start(address)
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.Echo.Shutdown(ctx)
}

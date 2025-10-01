package server

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/crypto"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/database"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/images"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/jwt"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/metrics"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/summarize"
)

type Server struct {
	*echo.Echo
	db  database.Database
	img images.API
	e   crypto.Encryptor
	j   jwt.Builder
	sum summarize.Summarizer

	demo   bool
	admins []int64
}

func New(
	db database.Database, imgClient images.API,
	e crypto.Encryptor, j jwt.Builder, sum summarize.Summarizer,
	demo bool, admins []int64,
) *Server {
	return &Server{
		Echo:   echo.New(),
		db:     db,
		img:    imgClient,
		e:      e,
		j:      j,
		demo:   demo,
		admins: admins,
		sum:    sum,
	}
}

const maxAge = 86400

func (s *Server) Setup() {
	s.HideBanner = true
	s.HidePort = true

	s.Use(middleware.Recover())
	s.Use(Logger())
	s.Use(metrics.PrometheusMiddleware())
	s.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{
			"http://localhost:3000",
			"http://localhost",
		},
		AllowMethods:     []string{echo.GET, echo.POST, echo.PUT, echo.DELETE, echo.PATCH, echo.OPTIONS},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
		AllowCredentials: true,
		MaxAge:           maxAge,
	}))

	s.Pre(middleware.RemoveTrailingSlash())

	// Prometheus metrics endpoint
	s.GET("/metrics", echo.WrapHandler(promhttp.Handler()))

	api := s.Group("/api/v1")

	api.GET("/health", func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	auth := api.Group("/auth")
	auth.POST("/login", s.Login)
	auth.POST("/logout", s.Logout)

	hotels := api.Group("/hotels", s.AuthMiddleware)
	hotels.GET("", s.Hotels)
	hotels.GET("/:id", s.Hotel)
	hotels.GET("/:id/img", s.HotelImage)
	hotels.POST("", s.CreateHotel, s.AdminMiddleware)
	hotels.POST("/:id/img", s.UploadHotelImage, s.AdminMiddleware)
	hotels.DELETE("/:id", s.DeleteHotel, s.AdminMiddleware)

	ratings := api.Group("/ratings", s.AuthMiddleware)
	ratings.GET("", s.HotelRatings)
	ratings.GET("/summary", s.HotelRatingsSummary)
	ratings.POST("/:id/ban", s.BanRating, s.AdminMiddleware)
	ratings.POST("/:id/unban", s.UnbanRating, s.AdminMiddleware)
	ratings.POST("", s.CreateRating)
}

func (s *Server) Start(address string) error {
	return s.Echo.Start(address)
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.Echo.Shutdown(ctx)
}

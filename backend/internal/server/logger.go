package server

import (
	"context"
	"log/slog"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/server/logger"
)

const (
	LevelEcho = slog.LevelError + 4
)

var log = logger.New()

func Logger() echo.MiddlewareFunc {
	beforeNextFunc := func(c echo.Context) {
		requestID := c.Response().Header().Get(echo.HeaderXRequestID)
		c.SetLogger(log.Echo(requestID))
	}

	logValuesFunc := func(c echo.Context, v middleware.RequestLoggerValues) error {
		attrs := []slog.Attr{
			slog.String("uri", v.URI),
			slog.Int("status", v.Status),
			slog.String("remote_ip", v.RemoteIP),
			slog.String("method", v.Method),
			slog.String("user_agent", v.UserAgent),
			slog.Duration("latency", v.Latency),
			slog.String("host", v.Host),
		}

		if v.Error != nil {
			attrs = append(attrs, slog.Any("error", v.Error))
		}

		log.LogAttrs(context.Background(), LevelEcho, "", attrs...)
		return nil
	}

	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		BeforeNextFunc: beforeNextFunc,
		LogValuesFunc:  logValuesFunc,
		LogStatus:      true,
		LogURI:         true,
		LogError:       true,
		LogRemoteIP:    true,
		LogLatency:     true,
		LogMethod:      true,
		LogUserAgent:   true,
		LogHost:        true,
	})
}

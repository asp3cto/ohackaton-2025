package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Netflix/go-env"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/config"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/crypto"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/database"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/images"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/jwt"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/metrics"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/recomms"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/server"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/summarize"
)

const (
	shutdownTimeout   = 5 * time.Second
	issuer            = "gofer-kupil-goban"
	collectorInterval = 30 * time.Second
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	l := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	var cfg config.Config
	_, err := env.UnmarshalFromEnviron(&cfg)
	if err != nil {
		l.Error("unmarshal env config", slog.Any("error", err))
		os.Exit(1)
	}

	poolCfg, err := pgxpool.ParseConfig(cfg.DBURL)
	if err != nil {
		l.Error("parse db config", slog.Any("error", err))
		os.Exit(1)
	}

	poolCfg.MaxConns = 10
	poolCfg.MinConns = 2

	conn, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		l.Error("connect to db", slog.Any("error", err))
		os.Exit(1)
	}

	if err := conn.Ping(ctx); err != nil {
		l.Error("ping db", slog.Any("error", err))
		os.Exit(1)
	}

	db := metrics.NewInstrumentedDatabase(database.New(conn))

	imgClient, err := images.NewClient(ctx, cfg.MinIOEndpoint, cfg.MinIOID, cfg.MinIOKey, cfg.MinIOBucket)
	if err != nil {
		l.Error("connect to minio", slog.Any("error", err))
		os.Exit(1)
	}

	e, err := crypto.NewGCMEncryptor(cfg.VKTokenSecret)
	if err != nil {
		l.Error("create encryptor", slog.Any("error", err))
		os.Exit(1)
	}

	j := jwt.NewHMACBuilder(issuer, cfg.JWTSecret)

	sum := summarize.NewOpenAIClient(cfg.OpenAIAPIKey, cfg.OpenAIBaseURL, cfg.OpenAIModel)

	s := server.New(db, imgClient, e, j, sum, cfg.DemoMode, cfg.Admins)
	s.Setup()

	go func() {
		if err := s.Start(cfg.Addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			l.Error("server start", slog.Any("error", err))
		}
	}()

	l.Info("server started", slog.String("addr", cfg.Addr))

	sh := recomms.NewScheduler(cfg.RecommsInterval, l, db)

	go sh.Run(ctx)

	go metrics.StartMetricsCollector(ctx, db, l, collectorInterval)

	<-ctx.Done()

	ctx, cancel = context.WithTimeout(context.Background(), shutdownTimeout)

	if err := s.Shutdown(ctx); err != nil {
		l.Error("server shutdown", slog.Any("error", err))
		os.Exit(1)
	}

	conn.Close()

	cancel()
}

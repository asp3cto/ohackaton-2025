// Package recomms provides a scheduler for updating recommendations.
package recomms

import (
	"context"
	"log/slog"
	"time"

	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/database"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/database/sqlc"
)

type Scheduler struct {
	interval int
	logger   *slog.Logger
	db       *database.Database
}

func NewScheduler(interval int, logger *slog.Logger, db *database.Database) *Scheduler {
	return &Scheduler{
		interval: interval,
		logger:   logger,
		db:       db,
	}
}

const (
	maxLimit   = 10
	maxDepth   = 3
	baseWeigth = 0.7
)

func (s *Scheduler) Run(ctx context.Context) error {
	t := time.NewTicker(time.Minute * time.Duration(s.interval))

	s.logger.InfoContext(ctx, "starting recommendations scheduler")

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			err := s.UpdateRecomms(ctx, maxLimit, maxDepth, baseWeigth)
			if err != nil {
				s.logger.ErrorContext(ctx, "updating recommendations", slog.Any("error", err))
			}
		}
	}
}

func (s *Scheduler) UpdateRecomms(ctx context.Context, maxLimit, maxDepth int, baseWeigth float64) error {
	users, err := s.db.GetAllUsers(ctx)
	if err != nil {
		return err
	}

	for _, user := range users {
		s.logger.InfoContext(ctx, "calculating recommendations for user: %d", slog.Int("userID", user.ID))
		err := s.db.CalculateUserRecommendations(
			ctx,
			sqlc.CalculateUserRecommendationsParams{
				UserID:     user.ID,
				MaxDepth:   maxDepth,
				BaseWeight: baseWeigth,
				MaxLimit:   maxLimit,
			},
		)
		if err != nil {
			s.logger.ErrorContext(
				ctx, "calculating recommendations for user",
				slog.Int("userID", user.ID), slog.Any("error", err),
			)
		}
	}
	return nil
}

// Package recomms provides a scheduler for updating recommendations.
package recomms

import (
	"context"
	"log/slog"
	"time"

	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/database"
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
			s.UpdateRecomms(ctx, maxLimit, maxDepth, baseWeigth)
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
		// s.db.CalculateUserRecommendations(
		// 	ctx,
		// 	sqlc.CalculateUserRecommendationsParams{
		// 		UserID: user.ID,
		// 		MaxDepth: maxDepth,
		// 		BaseWeight: baseWeigth,
		// 		MaxLimit: maxLimit,
		// 	},
		// )
	}
	return nil
}

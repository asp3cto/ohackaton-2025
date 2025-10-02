package metrics

import (
	"context"
	"log/slog"
	"strconv"
	"time"
)

const (
	successStatus = "success"
	errorStatus   = "error"
	failureStatus = "failure"
)

type MetricsUpdater interface {
	CountUsers(ctx context.Context) (int, error)
	CountHotels(ctx context.Context) (int, error)
	CountRatings(ctx context.Context) (int, error)
}

func UpdateHotelsCount(count int) {
	HotelsTotal.Set(float64(count))
}

func UpdateRatingsCount(count int) {
	RatingsTotal.Set(float64(count))
}

func UpdateUsersCount(count int) {
	UsersTotal.Set(float64(count))
}

func RecordAuthAttempt(success bool) {
	status := failureStatus
	if success {
		status = successStatus
	}
	AuthAttemptsTotal.WithLabelValues(status).Inc()
}

func RecordHotelView(hotelID int) {
	HotelViewsTotal.WithLabelValues(strconv.Itoa(hotelID)).Inc()
}

func RecordRatingCreation(hotelID int, rating int) {
	RatingCreationsTotal.WithLabelValues(
		strconv.Itoa(hotelID),
		strconv.Itoa(rating),
	).Inc()
}

func StartMetricsCollector(ctx context.Context, db MetricsUpdater, logger *slog.Logger, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Первое обновление сразу при старте
	updateMetrics(ctx, db, logger)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			updateMetrics(ctx, db, logger)
		}
	}
}

func updateMetrics(ctx context.Context, db MetricsUpdater, logger *slog.Logger) {
	usersCount, err := db.CountUsers(ctx)
	if err != nil {
		logger.ErrorContext(ctx, "failed to count users", slog.Any("error", err))
	} else {
		UpdateUsersCount(usersCount)
	}

	hotelsCount, err := db.CountHotels(ctx)
	if err != nil {
		logger.ErrorContext(ctx, "failed to count hotels", slog.Any("error", err))
	} else {
		UpdateHotelsCount(hotelsCount)
	}

	ratingsCount, err := db.CountRatings(ctx)
	if err != nil {
		logger.ErrorContext(ctx, "failed to count ratings", slog.Any("error", err))
	} else {
		UpdateRatingsCount(ratingsCount)
	}
}

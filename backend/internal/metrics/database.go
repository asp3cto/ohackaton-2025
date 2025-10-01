package metrics

import (
	"context"
	"time"

	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/database"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/database/sqlc"
)

// InstrumentedDatabase оборачивает Database для сбора метрик
type InstrumentedDatabase struct {
	database.Database
}

// NewInstrumentedDatabase создает новую обертку с метриками
func NewInstrumentedDatabase(db database.Database) *InstrumentedDatabase {
	return &InstrumentedDatabase{Database: db}
}

// ExecTx выполняет транзакцию с метриками
func (idb *InstrumentedDatabase) ExecTx(ctx context.Context, fn func(sqlc.Querier) error) error {
	start := time.Now()
	err := idb.Database.ExecTx(ctx, fn)
	
	status := "success"
	if err != nil {
		status = "error"
	}
	
	DBQueriesTotal.WithLabelValues("transaction", status).Inc()
	DBQueryDuration.WithLabelValues("transaction").Observe(time.Since(start).Seconds())
	
	return err
}

// Обертки для основных методов Querier с метриками
func (idb *InstrumentedDatabase) CreateHotel(ctx context.Context, arg sqlc.CreateHotelParams) (int, error) {
	start := time.Now()
	result, err := idb.Database.CreateHotel(ctx, arg)
	
	status := "success"
	if err != nil {
		status = "error"
	}
	
	DBQueriesTotal.WithLabelValues("create_hotel", status).Inc()
	DBQueryDuration.WithLabelValues("create_hotel").Observe(time.Since(start).Seconds())
	
	return result, err
}

func (idb *InstrumentedDatabase) CreateRating(ctx context.Context, arg sqlc.CreateRatingParams) (int, error) {
	start := time.Now()
	result, err := idb.Database.CreateRating(ctx, arg)
	
	status := "success"
	if err != nil {
		status = "error"
	}
	
	DBQueriesTotal.WithLabelValues("create_rating", status).Inc()
	DBQueryDuration.WithLabelValues("create_rating").Observe(time.Since(start).Seconds())
	
	return result, err
}

func (idb *InstrumentedDatabase) CreateUser(ctx context.Context, arg sqlc.CreateUserParams) (int, error) {
	start := time.Now()
	result, err := idb.Database.CreateUser(ctx, arg)
	
	status := "success"
	if err != nil {
		status = "error"
	}
	
	DBQueriesTotal.WithLabelValues("create_user", status).Inc()
	DBQueryDuration.WithLabelValues("create_user").Observe(time.Since(start).Seconds())
	
	return result, err
}

func (idb *InstrumentedDatabase) DeleteHotel(ctx context.Context, hotelID int) error {
	start := time.Now()
	err := idb.Database.DeleteHotel(ctx, hotelID)
	
	status := "success"
	if err != nil {
		status = "error"
	}
	
	DBQueriesTotal.WithLabelValues("delete_hotel", status).Inc()
	DBQueryDuration.WithLabelValues("delete_hotel").Observe(time.Since(start).Seconds())
	
	return err
}

func (idb *InstrumentedDatabase) HotelByID(ctx context.Context, arg sqlc.HotelByIDParams) (sqlc.HotelByIDRow, error) {
	start := time.Now()
	result, err := idb.Database.HotelByID(ctx, arg)
	
	status := "success"
	if err != nil {
		status = "error"
	}
	
	DBQueriesTotal.WithLabelValues("hotel_by_id", status).Inc()
	DBQueryDuration.WithLabelValues("hotel_by_id").Observe(time.Since(start).Seconds())
	
	return result, err
}

func (idb *InstrumentedDatabase) Hotels(ctx context.Context, userID int) ([]sqlc.HotelsRow, error) {
	start := time.Now()
	result, err := idb.Database.Hotels(ctx, userID)
	
	status := "success"
	if err != nil {
		status = "error"
	}
	
	DBQueriesTotal.WithLabelValues("hotels", status).Inc()
	DBQueryDuration.WithLabelValues("hotels").Observe(time.Since(start).Seconds())
	
	return result, err
}

func (idb *InstrumentedDatabase) UserIDByVKID(ctx context.Context, vkID int64) (int, error) {
	start := time.Now()
	result, err := idb.Database.UserIDByVKID(ctx, vkID)
	
	status := "success"
	if err != nil {
		status = "error"
	}
	
	DBQueriesTotal.WithLabelValues("user_id_by_vk_id", status).Inc()
	DBQueryDuration.WithLabelValues("user_id_by_vk_id").Observe(time.Since(start).Seconds())
	
	return result, err
}

func (idb *InstrumentedDatabase) GetRatingsForHotelByBanStatus(ctx context.Context, arg sqlc.GetRatingsForHotelByBanStatusParams) ([]sqlc.GetRatingsForHotelByBanStatusRow, error) {
	start := time.Now()
	result, err := idb.Database.GetRatingsForHotelByBanStatus(ctx, arg)
	
	status := "success"
	if err != nil {
		status = "error"
	}
	
	DBQueriesTotal.WithLabelValues("get_ratings_for_hotel_by_ban_status", status).Inc()
	DBQueryDuration.WithLabelValues("get_ratings_for_hotel_by_ban_status").Observe(time.Since(start).Seconds())
	
	return result, err
}

func (idb *InstrumentedDatabase) BanRating(ctx context.Context, ratingID int) error {
	start := time.Now()
	err := idb.Database.BanRating(ctx, ratingID)
	
	status := "success"
	if err != nil {
		status = "error"
	}
	
	DBQueriesTotal.WithLabelValues("ban_rating", status).Inc()
	DBQueryDuration.WithLabelValues("ban_rating").Observe(time.Since(start).Seconds())
	
	return err
}

func (idb *InstrumentedDatabase) UnbanRating(ctx context.Context, ratingID int) error {
	start := time.Now()
	err := idb.Database.UnbanRating(ctx, ratingID)
	
	status := "success"
	if err != nil {
		status = "error"
	}
	
	DBQueriesTotal.WithLabelValues("unban_rating", status).Inc()
	DBQueryDuration.WithLabelValues("unban_rating").Observe(time.Since(start).Seconds())
	
	return err
}

func (idb *InstrumentedDatabase) CreateFriendship(ctx context.Context, arg sqlc.CreateFriendshipParams) error {
	start := time.Now()
	err := idb.Database.CreateFriendship(ctx, arg)
	
	status := "success"
	if err != nil {
		status = "error"
	}
	
	DBQueriesTotal.WithLabelValues("create_friendship", status).Inc()
	DBQueryDuration.WithLabelValues("create_friendship").Observe(time.Since(start).Seconds())
	
	return err
}

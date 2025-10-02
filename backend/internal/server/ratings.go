package server

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/database/sqlc"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/metrics"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/server/types"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/summarize"
)

func (s *Server) HotelRatings(c echo.Context) error {
	ctx := c.Request().Context()
	userID, ok := c.Get("user_id").(int)
	if !ok {
		c.Logger().Error("could not get user_id from context")
		return echo.ErrInternalServerError
	}

	var getBanned bool
	getBannedParam := c.QueryParam("banned")
	switch getBannedParam {
	case "true":
		getBanned = true
	case "false", "":
		getBanned = false
	default:
		return echo.ErrBadRequest
	}

	idParam := c.QueryParam("hotel_id")
	if idParam == "" {
		ratings, err := s.db.GetAllRatingsByBanStatus(ctx, sqlc.GetAllRatingsByBanStatusParams{
			CurrentUserID: userID,
			Banned:        getBanned,
		})
		if err != nil {
			c.Logger().Error("getting all ratings from db", slog.Any("error", err))
			return echo.ErrInternalServerError
		}

		res := make([]types.RatingResponse, 0, len(ratings))
		for _, rating := range ratings {
			res = append(res, types.RatingResponse{
				ID:         rating.ID,
				HotelID:    rating.HotelID,
				Rating:     rating.Rating,
				ReviewText: rating.ReviewText,
				CreatedAt:  rating.CreatedAt,
				User: types.RatingUserInfo{
					ID:        rating.UserID,
					VkID:      rating.VkID,
					FirstName: rating.FirstName,
					LastName:  rating.LastName,
					AvatarUrl: rating.AvatarUrl,
					IsFriend:  rating.IsFriend,
				},
			})
		}

		return c.JSON(http.StatusOK, res)
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return echo.ErrBadRequest
	}

	ratings, err := s.db.GetRatingsForHotelByBanStatus(ctx,
		sqlc.GetRatingsForHotelByBanStatusParams{
			CurrentUserID: userID,
			HotelID:       id,
			Banned:        getBanned,
		},
	)
	if err != nil {
		c.Logger().Error("getting ratings from db", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	res := make([]types.RatingResponse, 0, len(ratings))
	for _, rating := range ratings {
		res = append(res, types.RatingResponse{
			ID:         rating.ID,
			HotelID:    rating.HotelID,
			Rating:     rating.Rating,
			ReviewText: rating.ReviewText,
			CreatedAt:  rating.CreatedAt,
			User: types.RatingUserInfo{
				ID:        rating.UserID,
				VkID:      rating.VkID,
				FirstName: rating.FirstName,
				LastName:  rating.LastName,
				AvatarUrl: rating.AvatarUrl,
				IsFriend:  rating.IsFriend,
			},
		})
	}

	return c.JSON(http.StatusOK, res)
}

const minFriendsForSummary = 2

func (s *Server) HotelRatingsSummary(c echo.Context) error {
	ctx := c.Request().Context()
	userID, ok := c.Get("user_id").(int)
	if !ok {
		c.Logger().Error("could not get user_id from context")
		return echo.ErrInternalServerError
	}

	idParam := c.QueryParam("hotel_id")
	if idParam == "" {
		return echo.ErrBadRequest
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return echo.ErrBadRequest
	}

	ratings, err := s.db.GetFriendRatingsForHotel(ctx, sqlc.GetFriendRatingsForHotelParams{
		CurrentUserID: userID,
		HotelID:       id,
	})
	if err != nil {
		c.Logger().Error("getting friend ratings from db", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	if len(ratings) < minFriendsForSummary {
		return c.JSON(http.StatusNoContent, nil)
	}

	// Extract friend IDs and prepare rating info
	friendIDs := make([]int, len(ratings))
	friendsRatings := make([]summarize.RatingInfo, len(ratings))
	for i := range ratings {
		friendIDs[i] = ratings[i].UserID
		friendsRatings[i] = summarize.RatingInfo{
			Rating:  ratings[i].Rating,
			Comment: ratings[i].ReviewText,
		}
	}

	summary, err := s.sum.SummarizeWithCache(context.Background(), id, friendIDs, friendsRatings)
	if err != nil {
		c.Logger().Error("summarizing ratings", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	return c.JSON(http.StatusOK, types.RatingsSummaryResponse{Summary: summary})
}

func (s *Server) BanRating(c echo.Context) error {
	idParam := c.Param("id")
	if idParam == "" {
		return echo.ErrBadRequest
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return echo.ErrBadRequest
	}

	err = s.db.BanRating(c.Request().Context(), id)
	if err != nil {
		c.Logger().Error("banning rating in db", err)
		return echo.ErrInternalServerError
	}

	return c.NoContent(http.StatusOK)
}

func (s *Server) UnbanRating(c echo.Context) error {
	idParam := c.Param("id")
	if idParam == "" {
		return echo.ErrBadRequest
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return echo.ErrBadRequest
	}

	err = s.db.UnbanRating(c.Request().Context(), id)
	if err != nil {
		c.Logger().Error("unbanning rating in db", err)
		return echo.ErrInternalServerError
	}

	return c.NoContent(http.StatusOK)
}

var ErrRatingAlreadyExists = echo.NewHTTPError(http.StatusConflict, "rating already exists")

func (s *Server) CreateRating(c echo.Context) error {
	ctx := c.Request().Context()
	userID, ok := c.Get("user_id").(int)
	if !ok {
		c.Logger().Error("could not get user_id from context")
		return echo.ErrInternalServerError
	}

	var req types.CreateRatingRequest
	if err := c.Bind(&req); err != nil {
		return echo.ErrBadRequest
	}

	if req.HotelID <= 0 || req.Rating < 1 || req.Rating > 5 || len(req.ReviewText) > 10000 {
		return echo.ErrBadRequest
	}

	exists, err := s.db.RatingExists(ctx, sqlc.RatingExistsParams{
		UserID:  userID,
		HotelID: req.HotelID,
	})
	if err != nil {
		c.Logger().Error("checking existing rating in db", err)
		return echo.ErrInternalServerError
	}

	if exists {
		return ErrRatingAlreadyExists
	}

	id, err := s.db.CreateRating(ctx, sqlc.CreateRatingParams{
		UserID:     userID,
		HotelID:    req.HotelID,
		Rating:     req.Rating,
		ReviewText: req.ReviewText,
		CreatedAt:  time.Now(),
	})
	if err != nil {
		c.Logger().Error("creating rating in db", err)
		return echo.ErrInternalServerError
	}

	// Записываем метрику создания рейтинга
	metrics.RecordRatingCreation(req.HotelID, req.Rating)

	return c.JSON(http.StatusCreated, types.CreateRatingResponse{ID: id})
}

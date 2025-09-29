package server

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/database/sqlc"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/server/types"
)

func (s *Server) HotelRatings(c echo.Context) error {
	ctx := c.Request().Context()

	getBanned := false

	getBannedParam := c.QueryParam("banned")
	if getBannedParam == "true" {
		getBanned = true
	} else if getBannedParam == "false" || getBannedParam == "" {
		getBanned = false
	} else {
		return echo.ErrBadRequest
	}

	idParam := c.QueryParam("hotel_id")
	if idParam == "" {
		ratings, err := s.db.GetAllRatingsByBanStatus(ctx, sqlc.GetAllRatingsByBanStatusParams{
			CurrentUserID: mockUserID,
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
					Username:  rating.UserName,
					AvatarUrl: "coming soon",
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
			CurrentUserID: mockUserID,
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
				ID:       rating.UserID,
				Username: rating.UserName,
				// TODO: use VK Avatar
				AvatarUrl: "coming soon",
				IsFriend:  rating.IsFriend,
			},
		})
	}

	return c.JSON(http.StatusOK, res)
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

var ErrRatingAlreadyExists = echo.NewHTTPError(http.StatusConflict, "rating already exists")

func (s *Server) CreateRating(c echo.Context) error {
	ctx := c.Request().Context()

	var req types.CreateRatingRequest
	if err := c.Bind(&req); err != nil {
		return echo.ErrBadRequest
	}

	if req.HotelID <= 0 || req.Rating < 1 || req.Rating > 5 || len(req.ReviewText) > 10000 {
		return echo.ErrBadRequest
	}

	exists, err := s.db.RatingExists(ctx, sqlc.RatingExistsParams{
		UserID:  mockUserID,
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
		UserID:     mockUserID,
		HotelID:    req.HotelID,
		Rating:     req.Rating,
		ReviewText: req.ReviewText,
		CreatedAt:  time.Now(),
	})
	if err != nil {
		c.Logger().Error("creating rating in db", err)
		return echo.ErrInternalServerError
	}

	return c.JSON(http.StatusCreated, types.CreateRatingResponse{ID: id})
}

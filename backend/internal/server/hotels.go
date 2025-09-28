package server

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/database/sqlc"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/images"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/server/types"
)

const mockUserID = 1

func (s *Server) Hotels(c echo.Context) error {
	hotels, err := s.db.Hotels(c.Request().Context(), mockUserID)
	if err != nil {
		c.Logger().Error("selecting hotels from db", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	if len(hotels) == 0 {
		return echo.ErrNotFound
	}

	result := make([]types.HotelResponse, 0, len(hotels))
	for _, hotel := range hotels {
		result = append(result, types.HotelResponse{
			ID:            hotel.ID,
			Name:          hotel.Name,
			Description:   hotel.Description,
			Location:      hotel.Location,
			OverallRating: hotel.OverallRating,
			FriendsRating: hotel.FriendsRating,
			PricePerNight: hotel.DailyPrice,
			ImageURL:      fmt.Sprintf("%s/%d/img", c.Path(), hotel.ID),
		})
	}

	return c.JSON(http.StatusOK, result)
}

func (s *Server) Hotel(c echo.Context) error {
	idParam := c.Param("id")
	if idParam == "" {
		return echo.ErrBadRequest
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return echo.ErrBadRequest
	}

	hotel, err := s.db.HotelByID(c.Request().Context(), sqlc.HotelByIDParams{
		UserID:  mockUserID,
		HotelID: id,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return echo.ErrNotFound
		}

		c.Logger().Error("selecting hotel by id from db", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	result := types.HotelResponse{
		ID:            hotel.ID,
		Name:          hotel.Name,
		Description:   hotel.Description,
		Location:      hotel.Location,
		OverallRating: hotel.OverallRating,
		FriendsRating: hotel.FriendsRating,
		PricePerNight: hotel.DailyPrice,
		ImageURL:      fmt.Sprintf("%s/%d/img", c.Path(), hotel.ID),
	}

	return c.JSON(http.StatusOK, result)
}

func (s *Server) HotelImage(c echo.Context) error {
	idParam := c.Param("id")
	if idParam == "" {
		return echo.ErrBadRequest
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return echo.ErrBadRequest
	}

	r, err := s.img.ByHotelID(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, images.ErrImageNotFound) {
			return echo.ErrNotFound
		}

		c.Logger().Error("fetching image", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	defer r.Close()

	return c.Stream(http.StatusOK, "image/jpeg", r)
}

func (s *Server) CreateHotel(c echo.Context) error {
	var req types.HotelCreateRequest
	if err := c.Bind(&req); err != nil {
		return echo.ErrBadRequest
	}

	if req.Name == "" || req.Description == "" || req.Location == "" || req.PricePerNight <= 0 {
		return echo.ErrBadRequest
	}

	id, err := s.db.CreateHotel(c.Request().Context(), sqlc.CreateHotelParams{
		Name:        req.Name,
		Description: req.Description,
		Location:    req.Location,
		DailyPrice:  req.PricePerNight,
	})
	if err != nil {
		c.Logger().Error("inserting hotel to db", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	return c.JSON(http.StatusCreated, types.HotelCreateResponse{ID: id})
}

func (s *Server) UploadHotelImage(c echo.Context) error {
	idParam := c.Param("id")
	if idParam == "" {
		return echo.ErrBadRequest
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return echo.ErrBadRequest
	}

	file, err := c.FormFile("image")
	if err != nil {
		return echo.ErrBadRequest
	}

	if file.Header.Get("Content-Type") != "image/jpeg" {
		return echo.ErrBadRequest
	}

	src, err := file.Open()
	if err != nil {
		return echo.ErrInternalServerError
	}
	defer src.Close()

	if err := s.img.Upload(c.Request().Context(), id, src); err != nil {
		c.Logger().Error("uploading image", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	return c.NoContent(http.StatusCreated)
}

func (s *Server) DeleteHotel(c echo.Context) error {
	idParam := c.Param("id")
	if idParam == "" {
		return echo.ErrBadRequest
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return echo.ErrBadRequest
	}

	err = s.db.DeleteHotel(c.Request().Context(), id)
	if err != nil {
		c.Logger().Error("deleting hotel from db", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	return c.NoContent(http.StatusOK)
}

func (s *Server) HotelImage(c echo.Context) error {
	idParam := c.Param("id")
	if idParam == "" {
		return echo.ErrBadRequest
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return echo.ErrBadRequest
	}

	r, err := s.img.ByHotelID(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, images.ErrImageNotFound) {
			return echo.ErrNotFound
		}

		c.Logger().Error("fetching image", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	defer r.Close()

	return c.Stream(http.StatusOK, "image/jpeg", r)
}

func (s *Server) CreateHotel(c echo.Context) error {
	var req types.HotelCreateRequest
	if err := c.Bind(&req); err != nil {
		return echo.ErrBadRequest
	}

	if req.Name == "" || req.Description == "" || req.Location == "" || req.PricePerNight <= 0 {
		return echo.ErrBadRequest
	}

	id, err := s.db.CreateHotel(c.Request().Context(), sqlc.CreateHotelParams{
		Name:        req.Name,
		Description: req.Description,
		Location:    req.Location,
		DailyPrice:  req.PricePerNight,
	})
	if err != nil {
		c.Logger().Error("inserting hotel to db", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	return c.JSON(http.StatusCreated, types.HotelCreateResponse{ID: id})
}

func (s *Server) UploadHotelImage(c echo.Context) error {
	idParam := c.Param("id")
	if idParam == "" {
		return echo.ErrBadRequest
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return echo.ErrBadRequest
	}

	file, err := c.FormFile("image")
	if err != nil {
		return echo.ErrBadRequest
	}

	src, err := file.Open()
	if err != nil {
		return echo.ErrInternalServerError
	}
	defer src.Close()

	if err := s.img.Upload(c.Request().Context(), id, src); err != nil {
		c.Logger().Error("uploading image", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	return c.NoContent(http.StatusCreated)
}

func (s *Server) DeleteHotel(c echo.Context) error {
	idParam := c.Param("id")
	if idParam == "" {
		return echo.ErrBadRequest
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return echo.ErrBadRequest
	}

	err = s.db.DeleteHotel(c.Request().Context(), id)
	if err != nil {
		c.Logger().Error("deleting hotel from db", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	return c.NoContent(http.StatusOK)
}

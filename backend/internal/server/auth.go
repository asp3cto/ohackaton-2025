package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"time"

	vkapi "github.com/SevereCloud/vksdk/v3/api"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/labstack/echo/v4"

	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/crypto"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/database/sqlc"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/jwt"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/metrics"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/recomms"
	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/server/types"
)

const (
	vkTokenExpiration = 1 * time.Hour
	demoFriendsCount  = 10
	demoRatingsCount  = 3
)

func (s *Server) Login(c echo.Context) error {
	ctx := c.Request().Context()

	var req types.AuthRequest
	if err := c.Bind(&req); err != nil {
		return echo.ErrBadRequest
	}

	if req.Code == "" || req.CodeVerifier == "" || req.DeviceID == "" || req.RedirectURI == "" ||
		req.ClientID == "" || req.State == "" {
		return echo.ErrBadRequest
	}

	token, err := s.fetchVKToken(req)
	if err != nil {
		c.Logger().Error("fetching vk token", slog.Any("error", err))
		metrics.RecordAuthAttempt(false)
		return echo.ErrUnauthorized
	}

	vk := vkapi.NewVK(token)
	vkUser, err := vk.AccountGetProfileInfo(vkapi.Params{})
	if err != nil {
		c.Logger().Warn("getting user info from vk", slog.Any("error", err))
		metrics.RecordAuthAttempt(false)
		return echo.ErrUnauthorized
	}

	enc, err := s.e.Encrypt(token)
	if err != nil {
		c.Logger().Error("encrypting vk token", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	avatarURL, err := vk.UsersGet(vkapi.Params{
		"fields": "photo_200",
	})
	if err != nil || len(avatarURL) == 0 {
		c.Logger().Warn("getting user avatar from vk", slog.Any("error", err))
	}

	var userID int

	userID, err = s.db.UserIDByVKID(ctx, int64(vkUser.ID))

	switch {
	case errors.Is(err, sql.ErrNoRows):
		userID, err = s.db.CreateUser(ctx, sqlc.CreateUserParams{
			CreatedAt:        time.Now(),
			VkID:             int64(vkUser.ID),
			EncryptedVkToken: enc.Ciphertext,
			Nonce:            enc.Nonce,
			FirstName:        vkUser.FirstName,
			LastName:         vkUser.LastName,
			AvatarUrl:        avatarURL[0].Photo200,
		})
		if err != nil {
			c.Logger().Error("creating user in db", slog.Any("error", err))
			return echo.ErrInternalServerError
		}

		// if demo mode is active, get friends and generate random ratings
		if s.demo {
			err = s.createDemoData(ctx, c, vk, userID)
			if err != nil {
				c.Logger().Error("creating demo data", slog.Any("error", err))
				return echo.ErrInternalServerError
			}
		} else {
			err = s.importContacts(ctx, c, vk, userID)
			if err != nil {
				c.Logger().Error("importing contacts", slog.Any("error", err))
				return echo.ErrInternalServerError
			}
		}
	case err != nil:
		c.Logger().Error("checking user in db", slog.Any("error", err))
		return echo.ErrInternalServerError
	default:
		err = s.db.UpdateVKCreds(ctx, sqlc.UpdateVKCredsParams{
			ID:               userID,
			EncryptedVkToken: enc.Ciphertext,
			Nonce:            enc.Nonce,
		})
		if err != nil {
			c.Logger().Error("updating vk creds in db", slog.Any("error", err))
			return echo.ErrInternalServerError
		}
	}

	err = s.db.CalculateUserRecommendations(ctx, sqlc.CalculateUserRecommendationsParams{
		UserID:     userID,
		MaxDepth:   recomms.MaxDepth,
		BaseWeight: recomms.BaseWeigth,
		MaxLimit:   recomms.MaxLimit,
	})
	if err != nil {
		c.Logger().Error("calculating user recommendations", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	// for simplicity, we ignore refreshing vk token, just make jwt with the same expiration time
	jwtToken, err := s.j.Build(userID, vkTokenExpiration)
	if err != nil {
		c.Logger().Error("building jwt token", slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	cookie := new(http.Cookie)
	cookie.Name = "jwt"
	cookie.Value = jwtToken
	cookie.Expires = time.Now().Add(vkTokenExpiration)
	cookie.Path = "/"
	cookie.HttpOnly = true
	cookie.SameSite = http.SameSiteLaxMode
	// in production, set Secure to true
	// cookie.Secure = true

	c.SetCookie(cookie)

	var isAdmin bool
	if slices.Contains(s.admins, int64(vkUser.ID)) {
		isAdmin = true
	}

	// Записываем успешную аутентификацию
	metrics.RecordAuthAttempt(true)

	return c.JSON(http.StatusOK, types.AuthResponse{
		ID:        userID,
		FirstName: vkUser.FirstName,
		LastName:  vkUser.LastName,
		AvatarURL: avatarURL[0].Photo200,
		IsAdmin:   isAdmin,
	})
}

type demoRating struct {
	Rating  int    `json:"rating"`
	Comment string `json:"comment"`
}

func (s *Server) createDemoData(ctx context.Context, c echo.Context, vk *vkapi.VK, userID int) error {
	friends, err := vk.FriendsGetFields(vkapi.Params{
		"fields": "photo_200_orig",
	})
	if err != nil {
		c.Logger().Error("getting friends from vk", slog.Any("error", err))
		return err
	}

	demoRatings, err := os.ReadFile("./demo_ratings.json")
	if err != nil {
		c.Logger().Error("reading demo ratings file", slog.Any("error", err))
		return err
	}

	var demoRatingsList []demoRating
	err = json.Unmarshal(demoRatings, &demoRatingsList)
	if err != nil {
		c.Logger().Error("unmarshalling demo ratings", slog.Any("error", err))
		return err
	}

	count := 0
	for _, f := range friends.Items {
		if count >= demoFriendsCount {
			break
		}

		exists, err := s.db.UserExistsByVKID(ctx, int64(f.ID))
		if err != nil {
			c.Logger().Error("checking friend in db", slog.Any("error", err))
			return err
		}

		if exists {
			continue
		}

		createdFriendID, err := s.db.CreateUser(ctx, sqlc.CreateUserParams{
			CreatedAt: gofakeit.DateRange(
				time.Now().AddDate(-4, 0, 0),
				time.Now().AddDate(-3, 0, 0),
			),
			VkID:             int64(f.ID),
			EncryptedVkToken: nil,
			Nonce:            nil,
			FirstName:        f.FirstName,
			LastName:         f.LastName,
			AvatarUrl:        f.Photo200Orig,
		})
		if err != nil {
			c.Logger().Error("creating friend in db", slog.Any("error", err))
			return err
		}

		// create ratings
		hotelIDs, err := s.db.RandomHotelIDs(ctx)
		if err != nil {
			c.Logger().Error("getting random hotel ids from db", slog.Any("error", err))
			return err
		}

		ratingsCount := 0
		for _, hotelID := range hotelIDs {
			if ratingsCount >= demoRatingsCount {
				break
			}

			ratingIndex := rand.Intn(len(demoRatingsList)) //nolint:gosec

			_, err = s.db.CreateRating(ctx, sqlc.CreateRatingParams{
				UserID:     createdFriendID,
				HotelID:    hotelID,
				Rating:     demoRatingsList[ratingIndex].Rating,
				ReviewText: demoRatingsList[ratingIndex].Comment,
				CreatedAt: gofakeit.DateRange(
					time.Now().AddDate(-3, 0, 0),
					time.Now(),
				),
			})
			if err != nil {
				c.Logger().Error("creating demo rating in db", slog.Any("error", err))
				return err
			}

			ratingsCount++
		}

		err = s.db.CreateFriendship(ctx, sqlc.CreateFriendshipParams{
			UserID:    userID,
			FriendID:  createdFriendID,
			CreatedAt: time.Now(),
		})
		if err != nil {
			c.Logger().Error("creating friendship in db", slog.Any("error", err))
			return err
		}

		count++
	}

	c.Logger().Debug(
		"demo mode: created user with friends",
		slog.Int("user_id", userID), slog.Int("friends_count", count),
	)

	return nil
}

func (s *Server) importContacts(ctx context.Context, c echo.Context, vk *vkapi.VK, userID int) error {
	friends, err := vk.FriendsGet(vkapi.Params{})
	if err != nil {
		c.Logger().Error("getting friends from vk", slog.Any("error", err))
		return err
	}

	for _, f := range friends.Items {
		exists, err := s.db.UserExistsByVKID(ctx, int64(f))
		if err != nil {
			c.Logger().Error("checking friend in db", slog.Any("error", err))
			return err
		}

		if !exists {
			continue
		}

		friendID, err := s.db.UserIDByVKID(ctx, int64(f))
		if err != nil {
			c.Logger().Error("getting friend id from db", slog.Any("error", err))
			return err
		}

		err = s.db.CreateFriendship(ctx, sqlc.CreateFriendshipParams{
			UserID:    userID,
			FriendID:  friendID,
			CreatedAt: time.Now(),
		})
		if err != nil {
			c.Logger().Error("creating friendship in db", slog.Any("error", err))
			return err
		}
	}

	return nil
}

func (s *Server) Logout(c echo.Context) error {
	cookie := new(http.Cookie)
	cookie.Name = "jwt"
	cookie.Value = ""
	cookie.Expires = time.Now().Add(-time.Hour)
	cookie.HttpOnly = true
	cookie.SameSite = http.SameSiteLaxMode
	cookie.Path = "/"
	// in production, set Secure to true
	// cookie.Secure = true

	c.SetCookie(cookie)

	return c.NoContent(http.StatusOK)
}

func (s *Server) AuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		cookie, err := c.Cookie("jwt")
		if err != nil {
			if errors.Is(err, http.ErrNoCookie) {
				return echo.ErrUnauthorized
			}

			c.Logger().Error("getting jwt cookie", slog.Any("error", err))
			return echo.ErrInternalServerError
		}

		claims, err := s.j.Parse(cookie.Value)
		if err != nil {
			if errors.Is(err, jwt.ErrInvalidToken) || errors.Is(err, jwt.ErrExpiredToken) {
				return echo.ErrUnauthorized
			}

			c.Logger().Error("parsing jwt token", slog.Any("error", err))
			return echo.ErrInternalServerError
		}

		userID, err := strconv.Atoi(claims.Subject)
		if err != nil {
			c.Logger().Error("converting user id from token", slog.Any("error", err))
			return echo.ErrInternalServerError
		}

		creds, err := s.db.VKCredsByUserID(c.Request().Context(), userID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return echo.ErrUnauthorized
			}

			c.Logger().Error("getting vk creds by user id", slog.Any("error", err))
			return echo.ErrInternalServerError
		}

		token, err := s.e.Decrypt(&crypto.EncryptedData{
			Ciphertext: creds.EncryptedVkToken,
			Nonce:      creds.Nonce,
		})
		if err != nil {
			c.Logger().Error("decrypting vk token", slog.Any("error", err))
			return echo.ErrInternalServerError
		}

		// can cause rate limits
		vk := vkapi.NewVK(token)
		_, err = vk.AccountGetProfileInfo(vkapi.Params{})
		if err != nil && !errors.Is(err, vkapi.ErrTooMany) {
			c.Logger().Warn("validating vk token", slog.Any("error", err))
			return echo.ErrUnauthorized
		}

		c.Set("user_id", userID)

		return next(c)
	}
}

func (s *Server) AdminMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		userID, ok := c.Get("user_id").(int)
		if !ok {
			c.Logger().Error("could not get user_id from context")
			return echo.ErrInternalServerError
		}

		isAdmin := false

		creds, err := s.db.VKCredsByUserID(c.Request().Context(), userID)
		if err != nil {
			c.Logger().Error("getting vk creds by user id", slog.Any("error", err))
			return echo.ErrInternalServerError
		}

		if slices.Contains(s.admins, creds.VkID) {
			isAdmin = true
		}

		if !isAdmin {
			return echo.ErrForbidden
		}

		return next(c)
	}
}

type vkAuthResponse struct {
	AccessToken string `json:"access_token"`
}

var ErrUnexpectedVKStatusCode = errors.New("unexpected vk status code")

const vkTimeout = 10 * time.Second

func (s *Server) fetchVKToken(creds types.AuthRequest) (string, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("code", creds.Code)
	data.Set("code_verifier", creds.CodeVerifier)
	data.Set("device_id", creds.DeviceID)
	data.Set("state", creds.State)
	data.Set("client_id", creds.ClientID)
	data.Set("redirect_uri", creds.RedirectURI)

	client := &http.Client{
		Timeout: vkTimeout,
	}

	resp, err := client.PostForm("https://id.vk.com/oauth2/auth", data) //nolint:noctx
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("code: %d, error: %w", resp.StatusCode, ErrUnexpectedVKStatusCode)
	}

	var vkResp vkAuthResponse
	err = json.NewDecoder(resp.Body).Decode(&vkResp)
	if err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return vkResp.AccessToken, nil
}

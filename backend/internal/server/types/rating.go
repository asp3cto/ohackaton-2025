package types

import "time"

type RatingResponse struct {
	ID         int            `json:"id"`
	HotelID    int            `json:"hotel_id"`
	Rating     int            `json:"rating"`
	ReviewText string         `json:"review_text"`
	CreatedAt  time.Time      `json:"created_at"`
	User       RatingUserInfo `json:"user"`
}

type RatingsResponse struct {
	Ratings       []RatingResponse `json:"ratings"`
	Summarization string           `json:"summarization,omitempty"`
}

type RatingUserInfo struct {
	ID        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	IsFriend  bool   `json:"is_friend"`
	AvatarUrl string `json:"avatar_url"`
}

type CreateRatingRequest struct {
	HotelID    int    `json:"hotel_id"`
	Rating     int    `json:"rating"`
	ReviewText string `json:"review_text"`
}

type CreateRatingResponse struct {
	ID int `json:"id"`
}

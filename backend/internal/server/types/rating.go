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

type RatingUserInfo struct {
	ID        int    `json:"id"`
	VkID      int64  `json:"vk_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	IsFriend  bool   `json:"is_friend"`
	AvatarUrl string `json:"avatar_url"`
}

type RatingsSummaryResponse struct {
	Summary string `json:"summary"`
}

type CreateRatingRequest struct {
	HotelID    int    `json:"hotel_id"`
	Rating     int    `json:"rating"`
	ReviewText string `json:"review_text"`
}

type CreateRatingResponse struct {
	ID int `json:"id"`
}

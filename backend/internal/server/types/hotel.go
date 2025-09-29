package types

type HotelResponse struct {
	ID            int     `json:"id"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	Location      string  `json:"location"`
	OverallRating float64 `json:"overall_rating"`
	FriendsRating float64 `json:"friends_rating"`
	PricePerNight float64 `json:"price_per_night"`
	ImageURL      string  `json:"image_url"`
}

type HotelCreateRequest struct {
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	Location      string  `json:"location"`
	PricePerNight float64 `json:"price_per_night"`
}

type HotelCreateResponse struct {
	ID int `json:"id"`
}

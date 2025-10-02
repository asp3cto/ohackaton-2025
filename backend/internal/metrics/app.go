package metrics

import (
	"strconv"
)

const (
	successStatus = "success"
	errorStatus   = "error"
	failureStatus = "failure"
)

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

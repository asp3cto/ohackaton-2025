package metrics

import (
	"strconv"
)

// UpdateHotelsCount обновляет счетчик отелей
func UpdateHotelsCount(count int) {
	HotelsTotal.Set(float64(count))
}

// UpdateRatingsCount обновляет счетчик рейтингов
func UpdateRatingsCount(count int) {
	RatingsTotal.Set(float64(count))
}

// UpdateUsersCount обновляет счетчик пользователей
func UpdateUsersCount(count int) {
	UsersTotal.Set(float64(count))
}

// RecordAuthAttempt записывает попытку аутентификации
func RecordAuthAttempt(success bool) {
	status := "failure"
	if success {
		status = "success"
	}
	AuthAttemptsTotal.WithLabelValues(status).Inc()
}

// RecordHotelView записывает просмотр отеля
func RecordHotelView(hotelID int) {
	HotelViewsTotal.WithLabelValues(strconv.Itoa(hotelID)).Inc()
}

// RecordRatingCreation записывает создание рейтинга
func RecordRatingCreation(hotelID int, rating int) {
	RatingCreationsTotal.WithLabelValues(
		strconv.Itoa(hotelID),
		strconv.Itoa(rating),
	).Inc()
}

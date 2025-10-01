package metrics

import (
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// PrometheusMiddleware создает middleware для сбора HTTP метрик
func PrometheusMiddleware() echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:   true,
		LogURI:      true,
		LogMethod:   true,
		LogLatency:  true,
		HandleError: true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			// Собираем метрики
			status := strconv.Itoa(v.Status)
			method := v.Method
			path := v.URI
			
			// Упрощаем path для группировки метрик
			normalizedPath := normalizePath(path)
			
			// Увеличиваем счетчик запросов
			HTTPRequestsTotal.WithLabelValues(method, normalizedPath, status).Inc()
			
			// Записываем время выполнения
			HTTPRequestDuration.WithLabelValues(method, normalizedPath).Observe(v.Latency.Seconds())
			
			return nil
		},
	})
}

// normalizePath упрощает путь для группировки метрик
func normalizePath(path string) string {
	// Заменяем ID в пути на placeholder
	if len(path) > 0 {
		// Простая нормализация - заменяем числа на :id
		// В реальном проекте можно использовать более сложную логику
		if path == "/api/v1/hotels" || path == "/api/v1/ratings" {
			return path
		}
		// Для путей с ID возвращаем базовый путь
		if len(path) > 10 && (path[:10] == "/api/v1/ho" || path[:10] == "/api/v1/ra") {
			if path[10:11] == "/" {
				return path[:10] + "/:id"
			}
		}
	}
	return path
}

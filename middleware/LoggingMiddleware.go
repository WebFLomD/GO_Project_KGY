package middleware

import (
	"log"
	"net/http"
	"time"
)

// Сохраняем HTTP-статус ответа
type statusRecorder struct {
	http.ResponseWriter
	status int
}

// Перехватываем отправку HTTP-статуса
func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// Middleware для логирования запросов
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		recorder := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(recorder, r)

		duration := time.Since(start)

		log.Printf(
			"%s %s | Status: %d | Duration: %v",
			r.Method,
			r.URL.Path,
			recorder.status,
			duration,
		)
	})
}

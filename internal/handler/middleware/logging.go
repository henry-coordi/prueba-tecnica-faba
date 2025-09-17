package middleware

import (
	"net/http"
	"time"
	"twitter-poc/internal/utils"
)

func LoggingMiddleware(logger *utils.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			
			wrapper := &responseWrapper{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}
			
			requestID := utils.GenerateID()
			r.Header.Set("X-Request-ID", requestID)
			
			logger.Info("Request started: %s %s [%s]", r.Method, r.URL.Path, requestID)
			
			next.ServeHTTP(wrapper, r)
			
			duration := time.Since(start)
			logger.Info("Request completed: %s %s [%s] - %d (%v)", 
				r.Method, r.URL.Path, requestID, wrapper.statusCode, duration)
		})
	}
}

type responseWrapper struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWrapper) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}
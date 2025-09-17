package middleware

import (
	"net/http"
	"twitter-poc/internal/handler/dto"
	"twitter-poc/internal/utils"
)

func RecoveryMiddleware(logger *utils.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					logger.Error("Panic recovered: %v", err)
					dto.WriteErrorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", "An internal server error occurred")
				}
			}()
			
			next.ServeHTTP(w, r)
		})
	}
}
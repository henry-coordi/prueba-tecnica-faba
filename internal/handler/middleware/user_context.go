package middleware

import (
	"context"
	"net/http"
	"strings"
	"twitter-poc/internal/handler/dto"
)

const UserIDContextKey = "userID"

func UserContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get("X-User-ID")
		
		if userID == "" {
			dto.WriteErrorResponse(w, http.StatusUnauthorized, "MISSING_USER_ID", "X-User-ID header is required")
			return
		}
		
		userID = strings.TrimSpace(userID)
		if userID == "" {
			dto.WriteErrorResponse(w, http.StatusUnauthorized, "INVALID_USER_ID", "X-User-ID cannot be empty")
			return
		}
		
		if len(userID) > 100 {
			dto.WriteErrorResponse(w, http.StatusBadRequest, "INVALID_USER_ID", "X-User-ID is too long")
			return
		}
		
		ctx := context.WithValue(r.Context(), UserIDContextKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetUserIDFromContext(ctx context.Context) string {
	if userID, ok := ctx.Value(UserIDContextKey).(string); ok {
		return userID
	}
	return ""
}
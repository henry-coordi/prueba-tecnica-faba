package middleware

import (
	"net/http"
	"strings"
	"twitter-poc/internal/handler/dto"
)

func ContentTypeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only check content type for POST requests that require JSON body
		if r.Method == "POST" && strings.HasPrefix(r.URL.Path, "/tweets") {
			contentType := r.Header.Get("Content-Type")
			if contentType == "" {
				dto.WriteErrorResponse(w, http.StatusBadRequest, "MISSING_CONTENT_TYPE", "Content-Type header is required for POST requests")
				return
			}
			
			if !strings.HasPrefix(contentType, "application/json") {
				dto.WriteErrorResponse(w, http.StatusUnsupportedMediaType, "INVALID_CONTENT_TYPE", "Content-Type must be application/json")
				return
			}
		}
		
		next.ServeHTTP(w, r)
	})
}
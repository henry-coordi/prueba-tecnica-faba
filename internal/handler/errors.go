package handler

import (
	"net/http"
	"twitter-poc/internal/domain"
	"twitter-poc/internal/handler/dto"
)

func HandleError(w http.ResponseWriter, err error) {
	switch e := err.(type) {
	case *domain.ValidationError:
		dto.WriteErrorResponse(w, http.StatusBadRequest, getErrorCode(e.Type), e.Message)
	case *domain.NotFoundError:
		dto.WriteErrorResponse(w, http.StatusNotFound, "NOT_FOUND", e.Message)
	case *domain.ConflictError:
		dto.WriteErrorResponse(w, http.StatusConflict, "CONFLICT", e.Message)
	default:
		dto.WriteErrorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", "An internal server error occurred")
	}
}

func getErrorCode(errorType string) string {
	switch errorType {
	case "content_too_long":
		return "TWEET_TOO_LONG"
	case "content_empty":
		return "TWEET_EMPTY"
	case "invalid_user_id":
		return "INVALID_USER_ID"
	case "self_follow":
		return "SELF_FOLLOW_NOT_ALLOWED"
	default:
		return "VALIDATION_ERROR"
	}
}
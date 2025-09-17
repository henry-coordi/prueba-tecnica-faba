package handler

import (
	"net/http"
	"strings"
	"twitter-poc/internal/handler/dto"
	"twitter-poc/internal/handler/middleware"
	"twitter-poc/internal/service"
)

type FollowHandler struct {
	followService service.FollowServiceInterface
}

func NewFollowHandler(followService service.FollowServiceInterface) *FollowHandler {
	return &FollowHandler{
		followService: followService,
	}
}

func (h *FollowHandler) FollowUser(w http.ResponseWriter, r *http.Request) {
	followerID := middleware.GetUserIDFromContext(r.Context())
	if followerID == "" {
		dto.WriteErrorResponse(w, http.StatusUnauthorized, "MISSING_USER_ID", "User ID not found in context")
		return
	}
	
	followingID := extractUserIDFromFollowPath(r.URL.Path)
	if followingID == "" {
		dto.WriteErrorResponse(w, http.StatusBadRequest, "INVALID_USER_ID", "Target user ID is required")
		return
	}
	
	if followerID == followingID {
		dto.WriteErrorResponse(w, http.StatusBadRequest, "SELF_FOLLOW_NOT_ALLOWED", "Cannot follow yourself")
		return
	}
	
	err := h.followService.FollowUser(followerID, followingID)
	if err != nil {
		HandleError(w, err)
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
}

func (h *FollowHandler) UnfollowUser(w http.ResponseWriter, r *http.Request) {
	followerID := middleware.GetUserIDFromContext(r.Context())
	if followerID == "" {
		dto.WriteErrorResponse(w, http.StatusUnauthorized, "MISSING_USER_ID", "User ID not found in context")
		return
	}
	
	followingID := extractUserIDFromFollowPath(r.URL.Path)
	if followingID == "" {
		dto.WriteErrorResponse(w, http.StatusBadRequest, "INVALID_USER_ID", "Target user ID is required")
		return
	}
	
	err := h.followService.UnfollowUser(followerID, followingID)
	if err != nil {
		HandleError(w, err)
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
}

func extractUserIDFromFollowPath(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) >= 3 && parts[1] == "follow" {
		return parts[2]
	}
	return ""
}
package handler

import (
	"net/http"
	"strconv"
	"twitter-poc/internal/handler/dto"
	"twitter-poc/internal/handler/middleware"
	"twitter-poc/internal/service"
)

type TimelineHandler struct {
	timelineService service.TimelineServiceInterface
}

func NewTimelineHandler(timelineService service.TimelineServiceInterface) *TimelineHandler {
	return &TimelineHandler{
		timelineService: timelineService,
	}
}

func (h *TimelineHandler) GetTimeline(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r.Context())
	if userID == "" {
		dto.WriteErrorResponse(w, http.StatusUnauthorized, "MISSING_USER_ID", "User ID not found in context")
		return
	}
	
	limit := 100 // default limit
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 && parsedLimit <= 1000 {
			limit = parsedLimit
		}
	}
	
	tweets, err := h.timelineService.GetTimeline(userID, limit)
	if err != nil {
		HandleError(w, err)
		return
	}
	
	response := dto.NewTweetResponses(tweets)
	dto.WriteJSONResponse(w, http.StatusOK, response)
}
package handler

import (
	"net/http"
	"strings"
	"twitter-poc/internal/handler/dto"
	"twitter-poc/internal/handler/middleware"
	"twitter-poc/internal/service"
)

type TweetHandler struct {
	tweetService service.TweetServiceInterface
}

func NewTweetHandler(tweetService service.TweetServiceInterface) *TweetHandler {
	return &TweetHandler{
		tweetService: tweetService,
	}
}

func (h *TweetHandler) CreateTweet(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r.Context())
	if userID == "" {
		dto.WriteErrorResponse(w, http.StatusUnauthorized, "MISSING_USER_ID", "User ID not found in context")
		return
	}
	
	req, err := dto.ParseCreateTweetRequest(r)
	if err != nil {
		dto.WriteErrorResponse(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}
	
	tweet, err := h.tweetService.CreateTweet(userID, req.Content)
	if err != nil {
		HandleError(w, err)
		return
	}
	
	response := dto.NewCreateTweetResponse(tweet)
	dto.WriteJSONResponse(w, http.StatusCreated, response)
}

func (h *TweetHandler) GetTweet(w http.ResponseWriter, r *http.Request) {
	tweetID := extractTweetIDFromPath(r.URL.Path)
	if tweetID == "" {
		dto.WriteErrorResponse(w, http.StatusBadRequest, "INVALID_TWEET_ID", "Tweet ID is required")
		return
	}
	
	tweet, err := h.tweetService.GetTweet(tweetID)
	if err != nil {
		HandleError(w, err)
		return
	}
	
	response := dto.NewTweetResponse(tweet)
	dto.WriteJSONResponse(w, http.StatusOK, response)
}

func extractTweetIDFromPath(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) >= 3 && parts[1] == "tweets" {
		return parts[2]
	}
	return ""
}
package dto

import (
	"encoding/json"
	"net/http"
	"time"
	"twitter-poc/internal/domain"
)

type CreateTweetResponse struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

type TweetResponse struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func NewCreateTweetResponse(tweet *domain.Tweet) *CreateTweetResponse {
	return &CreateTweetResponse{
		ID:        tweet.ID,
		CreatedAt: tweet.CreatedAt,
	}
}

func NewTweetResponse(tweet *domain.Tweet) *TweetResponse {
	return &TweetResponse{
		ID:        tweet.ID,
		UserID:    tweet.UserID,
		Content:   tweet.Content,
		CreatedAt: tweet.CreatedAt,
	}
}

func NewTweetResponses(tweets []*domain.Tweet) []*TweetResponse {
	responses := make([]*TweetResponse, len(tweets))
	for i, tweet := range tweets {
		responses[i] = NewTweetResponse(tweet)
	}
	return responses
}

func WriteJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func WriteErrorResponse(w http.ResponseWriter, statusCode int, code, message string) {
	response := ErrorResponse{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
		},
	}
	WriteJSONResponse(w, statusCode, response)
}
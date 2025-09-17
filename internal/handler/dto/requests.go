package dto

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type CreateTweetRequest struct {
	Content string `json:"content"`
}

func (r *CreateTweetRequest) Validate() error {
	r.Content = strings.TrimSpace(r.Content)
	
	if r.Content == "" {
		return errors.New("content cannot be empty")
	}
	
	if len(r.Content) > 280 {
		return errors.New("content exceeds 280 characters")
	}
	
	return nil
}

func ParseCreateTweetRequest(r *http.Request) (*CreateTweetRequest, error) {
	var req CreateTweetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, errors.New("invalid JSON format")
	}
	
	if err := req.Validate(); err != nil {
		return nil, err
	}
	
	return &req, nil
}
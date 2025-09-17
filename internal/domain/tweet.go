package domain

import (
	"errors"
	"strings"
	"time"
)

type Tweet struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

const MaxTweetLength = 280

var (
	ErrTweetTooLong  = errors.New("tweet exceeds 280 characters")
	ErrTweetEmpty    = errors.New("tweet content cannot be empty")
	ErrInvalidUserID = errors.New("user ID cannot be empty")
)

func NewTweet(id, userID, content string) (*Tweet, error) {
	if err := ValidateTweetContent(content); err != nil {
		return nil, err
	}

	if strings.TrimSpace(userID) == "" {
		return nil, ErrInvalidUserID
	}

	return &Tweet{
		ID:        id,
		UserID:    userID,
		Content:   strings.TrimSpace(content),
		CreatedAt: time.Now().UTC(),
	}, nil
}

func ValidateTweetContent(content string) error {
	trimmed := strings.TrimSpace(content)
	
	if trimmed == "" {
		return ErrTweetEmpty
	}
	
	if len(trimmed) > MaxTweetLength {
		return ErrTweetTooLong
	}
	
	return nil
}

func (t *Tweet) Validate() error {
	if err := ValidateTweetContent(t.Content); err != nil {
		return err
	}
	
	if strings.TrimSpace(t.UserID) == "" {
		return ErrInvalidUserID
	}
	
	return nil
}
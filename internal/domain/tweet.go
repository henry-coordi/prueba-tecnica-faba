package domain

import (
	"fmt"
	"strings"
	"time"
)

const MaxTweetLength = 280

// Tweet represents a user tweet in the system
type Tweet struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// NewTweet creates a new tweet with validation
func NewTweet(userID, content string) (*Tweet, error) {
	if err := ValidateTweetContent(content); err != nil {
		return nil, err
	}

	if strings.TrimSpace(userID) == "" {
		return nil, ErrInvalidUserID
	}

	return &Tweet{
		UserID:    userID,
		Content:   strings.TrimSpace(content),
		CreatedAt: time.Now(),
	}, nil
}

// ValidateTweetContent validates tweet content according to business rules
func ValidateTweetContent(content string) error {
	content = strings.TrimSpace(content)
	
	if content == "" {
		return ErrEmptyTweet
	}
	
	if len(content) > MaxTweetLength {
		return ErrTweetTooLong
	}
	
	return nil
}

// IsValid checks if the tweet is valid
func (t *Tweet) IsValid() error {
	if t.ID == "" {
		return ErrInvalidTweetID
	}
	
	if t.UserID == "" {
		return ErrInvalidUserID
	}
	
	if err := ValidateTweetContent(t.Content); err != nil {
		return err
	}
	
	if t.CreatedAt.IsZero() {
		return ErrInvalidTimestamp
	}
	
	return nil
}

// String returns a string representation of the tweet
func (t *Tweet) String() string {
	return fmt.Sprintf("Tweet{ID: %s, UserID: %s, Content: %.50s..., CreatedAt: %v}",
		t.ID, t.UserID, t.Content, t.CreatedAt)
}
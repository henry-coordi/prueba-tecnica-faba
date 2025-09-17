package domain

import (
	"fmt"
	"strings"
	"time"
)

// Follow represents a follow relationship between users
type Follow struct {
	FollowerID  string    `json:"follower_id"`
	FollowingID string    `json:"following_id"`
	CreatedAt   time.Time `json:"created_at"`
}

// NewFollow creates a new follow relationship with validation
func NewFollow(followerID, followingID string) (*Follow, error) {
	if err := ValidateFollowRelationship(followerID, followingID); err != nil {
		return nil, err
	}

	return &Follow{
		FollowerID:  followerID,
		FollowingID: followingID,
		CreatedAt:   time.Now(),
	}, nil
}

// ValidateFollowRelationship validates follow relationship according to business rules
func ValidateFollowRelationship(followerID, followingID string) error {
	followerID = strings.TrimSpace(followerID)
	followingID = strings.TrimSpace(followingID)
	
	if followerID == "" {
		return ErrInvalidFollowerID
	}
	
	if followingID == "" {
		return ErrInvalidFollowingID
	}
	
	if followerID == followingID {
		return ErrSelfFollow
	}
	
	return nil
}

// IsValid checks if the follow relationship is valid
func (f *Follow) IsValid() error {
	if err := ValidateFollowRelationship(f.FollowerID, f.FollowingID); err != nil {
		return err
	}
	
	if f.CreatedAt.IsZero() {
		return ErrInvalidTimestamp
	}
	
	return nil
}

// String returns a string representation of the follow relationship
func (f *Follow) String() string {
	return fmt.Sprintf("Follow{FollowerID: %s, FollowingID: %s, CreatedAt: %v}",
		f.FollowerID, f.FollowingID, f.CreatedAt)
}

// GetKey returns a unique key for this follow relationship
func (f *Follow) GetKey() string {
	return fmt.Sprintf("%s:%s", f.FollowerID, f.FollowingID)
}
package domain

import (
	"errors"
	"strings"
	"time"
)

type Follow struct {
	FollowerID  string    `json:"follower_id"`
	FollowingID string    `json:"following_id"`
	CreatedAt   time.Time `json:"created_at"`
}

var (
	ErrSelfFollow         = errors.New("users cannot follow themselves")
	ErrFollowerIDEmpty    = errors.New("follower ID cannot be empty")
	ErrFollowingIDEmpty   = errors.New("following ID cannot be empty")
	ErrAlreadyFollowing   = errors.New("already following this user")
	ErrNotFollowing       = errors.New("not following this user")
)

func NewFollow(followerID, followingID string) (*Follow, error) {
	if err := ValidateFollowRelationship(followerID, followingID); err != nil {
		return nil, err
	}

	return &Follow{
		FollowerID:  followerID,
		FollowingID: followingID,
		CreatedAt:   time.Now().UTC(),
	}, nil
}

func ValidateFollowRelationship(followerID, followingID string) error {
	followerID = strings.TrimSpace(followerID)
	followingID = strings.TrimSpace(followingID)

	if followerID == "" {
		return ErrFollowerIDEmpty
	}

	if followingID == "" {
		return ErrFollowingIDEmpty
	}

	if followerID == followingID {
		return ErrSelfFollow
	}

	return nil
}

func (f *Follow) Validate() error {
	return ValidateFollowRelationship(f.FollowerID, f.FollowingID)
}
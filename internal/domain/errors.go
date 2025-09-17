package domain

import "errors"

// Custom error types for HTTP handling
type ValidationError struct {
	Type    string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

type NotFoundError struct {
	Message string
}

func (e *NotFoundError) Error() string {
	return e.Message
}

type ConflictError struct {
	Message string
}

func (e *ConflictError) Error() string {
	return e.Message
}

// Tweet related errors
var (
	ErrEmptyTweet      = &ValidationError{Type: "content_empty", Message: "tweet content cannot be empty"}
	ErrTweetTooLong    = &ValidationError{Type: "content_too_long", Message: "tweet content exceeds maximum length"}
	ErrInvalidTweetID  = &ValidationError{Type: "invalid_tweet_id", Message: "invalid tweet ID"}
	ErrTweetNotFound   = &NotFoundError{Message: "tweet not found"}
)

// User related errors
var (
	ErrInvalidUserID = &ValidationError{Type: "invalid_user_id", Message: "invalid user ID"}
)

// Follow related errors
var (
	ErrInvalidFollowerID   = &ValidationError{Type: "invalid_user_id", Message: "invalid follower ID"}
	ErrInvalidFollowingID  = &ValidationError{Type: "invalid_user_id", Message: "invalid following ID"}
	ErrSelfFollow          = &ValidationError{Type: "self_follow", Message: "users cannot follow themselves"}
	ErrFollowNotFound      = &NotFoundError{Message: "follow relationship not found"}
	ErrAlreadyFollowing    = &ConflictError{Message: "already following this user"}
	ErrNotFollowing        = &ConflictError{Message: "not following this user"}
)

// General errors
var (
	ErrInvalidTimestamp = &ValidationError{Type: "invalid_timestamp", Message: "invalid timestamp"}
	ErrInvalidLimit     = &ValidationError{Type: "invalid_limit", Message: "invalid limit parameter"}
	ErrInvalidOffset    = &ValidationError{Type: "invalid_offset", Message: "invalid offset parameter"}
)

// Repository errors
var (
	ErrRepositoryFailure = errors.New("repository operation failed")
	ErrDuplicateEntry    = errors.New("duplicate entry")
	ErrConcurrentUpdate  = errors.New("concurrent update detected")
)
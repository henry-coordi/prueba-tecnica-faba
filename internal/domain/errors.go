package domain

import "errors"

// Tweet related errors
var (
	ErrEmptyTweet      = errors.New("tweet content cannot be empty")
	ErrTweetTooLong    = errors.New("tweet content exceeds maximum length")
	ErrInvalidTweetID  = errors.New("invalid tweet ID")
	ErrTweetNotFound   = errors.New("tweet not found")
)

// User related errors
var (
	ErrInvalidUserID = errors.New("invalid user ID")
)

// Follow related errors
var (
	ErrInvalidFollowerID   = errors.New("invalid follower ID")
	ErrInvalidFollowingID  = errors.New("invalid following ID")
	ErrSelfFollow          = errors.New("users cannot follow themselves")
	ErrFollowNotFound      = errors.New("follow relationship not found")
	ErrAlreadyFollowing    = errors.New("already following this user")
	ErrNotFollowing        = errors.New("not following this user")
)

// General errors
var (
	ErrInvalidTimestamp = errors.New("invalid timestamp")
	ErrInvalidLimit     = errors.New("invalid limit parameter")
	ErrInvalidOffset    = errors.New("invalid offset parameter")
)

// Repository errors
var (
	ErrRepositoryFailure = errors.New("repository operation failed")
	ErrDuplicateEntry    = errors.New("duplicate entry")
	ErrConcurrentUpdate  = errors.New("concurrent update detected")
)
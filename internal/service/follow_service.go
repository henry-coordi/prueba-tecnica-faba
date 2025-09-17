package service

import (
	"time"
	"twitter-poc/internal/domain"
	"twitter-poc/internal/utils"
)

// FollowServiceInterface defines the interface for follow business operations
type FollowServiceInterface interface {
	FollowUser(followerID, followingID string) error
	UnfollowUser(followerID, followingID string) error
	GetFollowing(userID string) ([]string, error)
	GetFollowers(userID string) ([]string, error)
	IsFollowing(followerID, followingID string) (bool, error)
	GetFollowStats(userID string) (following int, followers int, err error)
}

// FollowService handles follow relationship business logic and validation
type FollowService struct {
	repo   domain.FollowRepository
	logger *utils.Logger
}

// NewFollowService creates a new follow service with dependency injection
func NewFollowService(repo domain.FollowRepository, logger *utils.Logger) *FollowService {
	return &FollowService{
		repo:   repo,
		logger: logger,
	}
}

// FollowUser creates a follow relationship between two users
func (s *FollowService) FollowUser(followerID, followingID string) error {
	startTime := time.Now()
	defer func() {
		s.logger.Debug("FollowUser operation took %v", time.Since(startTime))
	}()

	// Validate user IDs
	if !utils.IsValidID(followerID) {
		s.logger.Warn("Invalid follower ID provided: %s", followerID)
		return domain.ErrInvalidFollowerID
	}

	if !utils.IsValidID(followingID) {
		s.logger.Warn("Invalid following ID provided: %s", followingID)
		return domain.ErrInvalidFollowingID
	}

	// Prevent self-following
	if followerID == followingID {
		s.logger.Warn("User %s attempted to follow themselves", followerID)
		return domain.ErrSelfFollow
	}

	// Check if already following
	isAlreadyFollowing, err := s.repo.IsFollowing(followerID, followingID)
	if err != nil {
		s.logger.Error("Failed to check follow status between %s and %s: %v", followerID, followingID, err)
		return err
	}

	if isAlreadyFollowing {
		s.logger.Debug("User %s is already following %s", followerID, followingID)
		return domain.ErrAlreadyFollowing
	}

	// Create the follow relationship
	if err := s.repo.Follow(followerID, followingID); err != nil {
		s.logger.Error("Failed to create follow relationship from %s to %s: %v", followerID, followingID, err)
		return err
	}

	s.logger.Info("User %s successfully followed %s", followerID, followingID)
	return nil
}

// UnfollowUser removes a follow relationship between two users
func (s *FollowService) UnfollowUser(followerID, followingID string) error {
	startTime := time.Now()
	defer func() {
		s.logger.Debug("UnfollowUser operation took %v", time.Since(startTime))
	}()

	// Validate user IDs
	if !utils.IsValidID(followerID) {
		s.logger.Warn("Invalid follower ID provided: %s", followerID)
		return domain.ErrInvalidFollowerID
	}

	if !utils.IsValidID(followingID) {
		s.logger.Warn("Invalid following ID provided: %s", followingID)
		return domain.ErrInvalidFollowingID
	}

	// Prevent self-unfollowing (should not happen, but good to check)
	if followerID == followingID {
		s.logger.Warn("User %s attempted to unfollow themselves", followerID)
		return domain.ErrSelfFollow
	}

	// Check if currently following
	isCurrentlyFollowing, err := s.repo.IsFollowing(followerID, followingID)
	if err != nil {
		s.logger.Error("Failed to check follow status between %s and %s: %v", followerID, followingID, err)
		return err
	}

	if !isCurrentlyFollowing {
		s.logger.Debug("User %s is not following %s", followerID, followingID)
		return domain.ErrNotFollowing
	}

	// Remove the follow relationship
	if err := s.repo.Unfollow(followerID, followingID); err != nil {
		s.logger.Error("Failed to remove follow relationship from %s to %s: %v", followerID, followingID, err)
		return err
	}

	s.logger.Info("User %s successfully unfollowed %s", followerID, followingID)
	return nil
}

// GetFollowing returns a list of user IDs that the given user is following
func (s *FollowService) GetFollowing(userID string) ([]string, error) {
	startTime := time.Now()
	defer func() {
		s.logger.Debug("GetFollowing operation took %v", time.Since(startTime))
	}()

	// Validate user ID
	if !utils.IsValidID(userID) {
		s.logger.Warn("Invalid user ID provided: %s", userID)
		return nil, domain.ErrInvalidUserID
	}

	// Retrieve from repository
	following, err := s.repo.GetFollowing(userID)
	if err != nil {
		s.logger.Error("Failed to get following list for user %s: %v", userID, err)
		return nil, err
	}

	s.logger.Debug("Successfully retrieved %d following for user %s", len(following), userID)
	return following, nil
}

// GetFollowers returns a list of user IDs that are following the given user
func (s *FollowService) GetFollowers(userID string) ([]string, error) {
	startTime := time.Now()
	defer func() {
		s.logger.Debug("GetFollowers operation took %v", time.Since(startTime))
	}()

	// Validate user ID
	if !utils.IsValidID(userID) {
		s.logger.Warn("Invalid user ID provided: %s", userID)
		return nil, domain.ErrInvalidUserID
	}

	// Retrieve from repository
	followers, err := s.repo.GetFollowers(userID)
	if err != nil {
		s.logger.Error("Failed to get followers list for user %s: %v", userID, err)
		return nil, err
	}

	s.logger.Debug("Successfully retrieved %d followers for user %s", len(followers), userID)
	return followers, nil
}

// IsFollowing checks if followerID is following followingID
func (s *FollowService) IsFollowing(followerID, followingID string) (bool, error) {
	startTime := time.Now()
	defer func() {
		s.logger.Debug("IsFollowing operation took %v", time.Since(startTime))
	}()

	// Validate user IDs
	if !utils.IsValidID(followerID) {
		s.logger.Warn("Invalid follower ID provided: %s", followerID)
		return false, domain.ErrInvalidFollowerID
	}

	if !utils.IsValidID(followingID) {
		s.logger.Warn("Invalid following ID provided: %s", followingID)
		return false, domain.ErrInvalidFollowingID
	}

	// Check relationship
	isFollowing, err := s.repo.IsFollowing(followerID, followingID)
	if err != nil {
		s.logger.Error("Failed to check follow status between %s and %s: %v", followerID, followingID, err)
		return false, err
	}

	s.logger.Debug("Follow status check: %s -> %s = %t", followerID, followingID, isFollowing)
	return isFollowing, nil
}

// GetFollowStats returns the follow statistics for a user
func (s *FollowService) GetFollowStats(userID string) (following int, followers int, err error) {
	startTime := time.Now()
	defer func() {
		s.logger.Debug("GetFollowStats operation took %v", time.Since(startTime))
	}()

	// Validate user ID
	if !utils.IsValidID(userID) {
		s.logger.Warn("Invalid user ID provided: %s", userID)
		return 0, 0, domain.ErrInvalidUserID
	}

	// Get stats from repository
	following, followers, err = s.repo.GetFollowCount(userID)
	if err != nil {
		s.logger.Error("Failed to get follow stats for user %s: %v", userID, err)
		return 0, 0, err
	}

	s.logger.Debug("Follow stats for user %s: following %d, followers %d", userID, following, followers)
	return following, followers, nil
}

// ValidateFollowRelationship validates that a follow relationship is valid
func (s *FollowService) ValidateFollowRelationship(followerID, followingID string) error {
	// This is a utility method that can be used by other services
	return domain.ValidateFollowRelationship(followerID, followingID)
}

// GetServiceStats returns statistics about the follow service
func (s *FollowService) GetServiceStats() map[string]interface{} {
	// This is a utility method for monitoring/debugging
	return map[string]interface{}{
		"service_type": "FollowService",
		"timestamp":    utils.GetCurrentTime(),
	}
}
package service

import (
	"time"
	"twitter-poc/internal/domain"
	"twitter-poc/internal/utils"
)

// TimelineServiceInterface defines the interface for timeline business operations
type TimelineServiceInterface interface {
	GetTimeline(userID string, limit int) ([]*domain.Tweet, error)
	GetUserTimeline(userID string, limit int) ([]*domain.Tweet, error)
}

// TimelineService handles timeline generation and aggregation logic
type TimelineService struct {
	tweetRepo  domain.TweetRepository
	followRepo domain.FollowRepository
	logger     *utils.Logger
}

// NewTimelineService creates a new timeline service with dependency injection
func NewTimelineService(tweetRepo domain.TweetRepository, followRepo domain.FollowRepository, logger *utils.Logger) *TimelineService {
	return &TimelineService{
		tweetRepo:  tweetRepo,
		followRepo: followRepo,
		logger:     logger,
	}
}

// GetTimeline generates a timeline for a user containing tweets from users they follow
func (s *TimelineService) GetTimeline(userID string, limit int) ([]*domain.Tweet, error) {
	startTime := time.Now()
	defer func() {
		s.logger.Debug("GetTimeline operation took %v", time.Since(startTime))
	}()

	// Validate user ID
	if !utils.IsValidID(userID) {
		s.logger.Warn("Invalid user ID provided: %s", userID)
		return nil, domain.ErrInvalidUserID
	}

	// Validate and set default limit
	if limit <= 0 {
		s.logger.Warn("Invalid limit provided: %d, using default", limit)
		limit = 100 // Default timeline limit
	}

	// Set reasonable maximum limit to prevent excessive memory usage
	const maxLimit = 1000
	if limit > maxLimit {
		limit = maxLimit
		s.logger.Debug("Limit reduced to maximum allowed: %d", maxLimit)
	}

	// Get list of users that this user follows
	following, err := s.followRepo.GetFollowing(userID)
	if err != nil {
		s.logger.Error("Failed to get following list for user %s: %v", userID, err)
		return nil, err
	}

	// If user is not following anyone, return empty timeline
	if len(following) == 0 {
		s.logger.Debug("User %s is not following anyone, returning empty timeline", userID)
		return []*domain.Tweet{}, nil
	}

	// Get tweets from all followed users
	tweets, err := s.tweetRepo.GetByUserIDs(following, limit)
	if err != nil {
		s.logger.Error("Failed to get tweets for timeline of user %s: %v", userID, err)
		return nil, err
	}

	s.logger.Info("Generated timeline for user %s: %d tweets from %d followed users", 
		userID, len(tweets), len(following))
	
	return tweets, nil
}

// GetUserTimeline gets tweets posted by a specific user (their own timeline)
func (s *TimelineService) GetUserTimeline(userID string, limit int) ([]*domain.Tweet, error) {
	startTime := time.Now()
	defer func() {
		s.logger.Debug("GetUserTimeline operation took %v", time.Since(startTime))
	}()

	// Validate user ID
	if !utils.IsValidID(userID) {
		s.logger.Warn("Invalid user ID provided: %s", userID)
		return nil, domain.ErrInvalidUserID
	}

	// Validate and set default limit
	if limit <= 0 {
		s.logger.Warn("Invalid limit provided: %d, using default", limit)
		limit = 100 // Default user timeline limit
	}

	// Set reasonable maximum limit
	const maxLimit = 1000
	if limit > maxLimit {
		limit = maxLimit
		s.logger.Debug("Limit reduced to maximum allowed: %d", maxLimit)
	}

	// Get user's own tweets
	tweets, err := s.tweetRepo.GetByUserID(userID, limit)
	if err != nil {
		s.logger.Error("Failed to get user timeline for user %s: %v", userID, err)
		return nil, err
	}

	s.logger.Debug("Retrieved user timeline for %s: %d tweets", userID, len(tweets))
	return tweets, nil
}

// GetTimelineStats returns statistics about timeline generation
func (s *TimelineService) GetTimelineStats(userID string) (map[string]interface{}, error) {
	// Validate user ID
	if !utils.IsValidID(userID) {
		return nil, domain.ErrInvalidUserID
	}

	// Get follow stats
	following, followers, err := s.followRepo.GetFollowCount(userID)
	if err != nil {
		s.logger.Error("Failed to get follow stats for user %s: %v", userID, err)
		return nil, err
	}

	// Get user's tweet count (this is an additional method we might add to the repository)
	// For now, we'll get a sample to estimate
	userTweets, err := s.tweetRepo.GetByUserID(userID, 1000) // Get up to 1000 to count
	if err != nil {
		s.logger.Error("Failed to get user tweets for stats %s: %v", userID, err)
		return nil, err
	}

	stats := map[string]interface{}{
		"user_id":           userID,
		"following_count":   following,
		"followers_count":   followers,
		"user_tweet_count":  len(userTweets),
		"timestamp":         utils.GetCurrentTime(),
		"service_type":      "TimelineService",
	}

	s.logger.Debug("Generated timeline stats for user %s", userID)
	return stats, nil
}

// GetTimelinePreview gets a limited preview of the timeline for quick checks
func (s *TimelineService) GetTimelinePreview(userID string) ([]*domain.Tweet, error) {
	// Get a small preview (5 tweets) for quick timeline checks
	const previewLimit = 5
	return s.GetTimeline(userID, previewLimit)
}

// RefreshTimeline is a placeholder for future caching implementation
// In a real system, this might invalidate cache and regenerate timeline
func (s *TimelineService) RefreshTimeline(userID string) error {
	// Validate user ID
	if !utils.IsValidID(userID) {
		return domain.ErrInvalidUserID
	}

	// For now, this is a no-op since we don't have caching
	// In a real implementation, this would:
	// 1. Clear cached timeline for the user
	// 2. Optionally pre-generate new timeline
	// 3. Update any real-time subscribers

	s.logger.Debug("Timeline refresh requested for user %s (no-op in current implementation)", userID)
	return nil
}

// ValidateTimelineAccess checks if a user has permission to view a timeline
func (s *TimelineService) ValidateTimelineAccess(requesterID, targetUserID string) error {
	// Basic validation - in a real system this might check privacy settings
	if !utils.IsValidID(requesterID) {
		return domain.ErrInvalidUserID
	}
	
	if !utils.IsValidID(targetUserID) {
		return domain.ErrInvalidUserID
	}

	// For this POC, all timelines are public
	// In a real system, you might check:
	// - Is the target user's profile private?
	// - Is the requester blocked by the target user?
	// - Does the requester have permission to view this timeline?

	return nil
}
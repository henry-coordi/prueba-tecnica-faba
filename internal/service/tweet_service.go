package service

import (
	"strings"
	"time"
	"twitter-poc/internal/domain"
	"twitter-poc/internal/utils"
)

// TweetServiceInterface defines the interface for tweet business operations
type TweetServiceInterface interface {
	CreateTweet(userID, content string) (*domain.Tweet, error)
	GetTweet(tweetID string) (*domain.Tweet, error)
	GetUserTweets(userID string, limit int) ([]*domain.Tweet, error)
}

// TweetService handles tweet business logic and validation
type TweetService struct {
	repo   domain.TweetRepository
	logger *utils.Logger
}

// NewTweetService creates a new tweet service with dependency injection
func NewTweetService(repo domain.TweetRepository, logger *utils.Logger) *TweetService {
	return &TweetService{
		repo:   repo,
		logger: logger,
	}
}

// CreateTweet creates a new tweet with validation and ID generation
func (s *TweetService) CreateTweet(userID, content string) (*domain.Tweet, error) {
	startTime := time.Now()
	defer func() {
		s.logger.Debug("CreateTweet operation took %v", time.Since(startTime))
	}()

	// Validate user ID
	if !utils.IsValidID(userID) {
		s.logger.Warn("Invalid user ID provided: %s", userID)
		return nil, domain.ErrInvalidUserID
	}

	// Sanitize and validate content
	sanitizedContent := s.sanitizeContent(content)
	if err := s.validateContent(sanitizedContent); err != nil {
		s.logger.Warn("Tweet content validation failed for user %s: %v", userID, err)
		return nil, err
	}

	// Create tweet entity
	tweet, err := domain.NewTweet(userID, sanitizedContent)
	if err != nil {
		s.logger.Error("Failed to create tweet entity for user %s: %v", userID, err)
		return nil, err
	}

	// Generate unique ID
	tweet.ID = utils.GenerateTweetID()

	// Set creation timestamp
	tweet.CreatedAt = utils.GetCurrentTime()

	// Persist to repository
	if err := s.repo.Create(tweet); err != nil {
		s.logger.Error("Failed to persist tweet %s for user %s: %v", tweet.ID, userID, err)
		return nil, err
	}

	s.logger.Info("Successfully created tweet %s for user %s", tweet.ID, userID)
	return tweet, nil
}

// GetTweet retrieves a tweet by its ID
func (s *TweetService) GetTweet(tweetID string) (*domain.Tweet, error) {
	startTime := time.Now()
	defer func() {
		s.logger.Debug("GetTweet operation took %v", time.Since(startTime))
	}()

	// Validate tweet ID
	if !utils.IsValidID(tweetID) {
		s.logger.Warn("Invalid tweet ID provided: %s", tweetID)
		return nil, domain.ErrInvalidTweetID
	}

	// Retrieve from repository
	tweet, err := s.repo.GetByID(tweetID)
	if err != nil {
		if err == domain.ErrTweetNotFound {
			s.logger.Debug("Tweet not found: %s", tweetID)
		} else {
			s.logger.Error("Failed to retrieve tweet %s: %v", tweetID, err)
		}
		return nil, err
	}

	s.logger.Debug("Successfully retrieved tweet %s", tweetID)
	return tweet, nil
}

// GetUserTweets retrieves tweets for a specific user with pagination
func (s *TweetService) GetUserTweets(userID string, limit int) ([]*domain.Tweet, error) {
	startTime := time.Now()
	defer func() {
		s.logger.Debug("GetUserTweets operation took %v", time.Since(startTime))
	}()

	// Validate user ID
	if !utils.IsValidID(userID) {
		s.logger.Warn("Invalid user ID provided: %s", userID)
		return nil, domain.ErrInvalidUserID
	}

	// Validate limit
	if limit <= 0 {
		s.logger.Warn("Invalid limit provided: %d", limit)
		return nil, domain.ErrInvalidLimit
	}

	// Set reasonable maximum limit to prevent excessive memory usage
	const maxLimit = 1000
	if limit > maxLimit {
		limit = maxLimit
		s.logger.Debug("Limit reduced to maximum allowed: %d", maxLimit)
	}

	// Retrieve from repository
	tweets, err := s.repo.GetByUserID(userID, limit)
	if err != nil {
		s.logger.Error("Failed to retrieve tweets for user %s: %v", userID, err)
		return nil, err
	}

	s.logger.Debug("Successfully retrieved %d tweets for user %s", len(tweets), userID)
	return tweets, nil
}

// sanitizeContent cleans and normalizes tweet content
func (s *TweetService) sanitizeContent(content string) string {
	// Trim whitespace
	content = strings.TrimSpace(content)
	
	// Replace multiple consecutive whitespace with single spaces
	content = strings.Join(strings.Fields(content), " ")
	
	// Basic HTML sanitization - remove common tags
	content = strings.ReplaceAll(content, "<script>", "")
	content = strings.ReplaceAll(content, "</script>", "")
	content = strings.ReplaceAll(content, "<", "&lt;")
	content = strings.ReplaceAll(content, ">", "&gt;")
	
	return content
}

// validateContent validates tweet content according to business rules
func (s *TweetService) validateContent(content string) error {
	// Check if content is empty
	if content == "" {
		return domain.ErrEmptyTweet
	}

	// Check character limit
	if len(content) > domain.MaxTweetLength {
		return domain.ErrTweetTooLong
	}

	// Additional validation rules can be added here
	// For example: checking for spam, inappropriate content, etc.

	return nil
}

// GetTweetStats returns statistics about tweets in the system
func (s *TweetService) GetTweetStats() map[string]interface{} {
	// This is a utility method for monitoring/debugging
	// In a real system, this might be in a separate admin service
	return map[string]interface{}{
		"service_type": "TweetService",
		"timestamp":    utils.GetCurrentTime(),
	}
}
package memory

import (
	"sort"
	"sync"
	"twitter-poc/internal/domain"
	"twitter-poc/internal/utils"
)

// MemoryTweetRepository implements the TweetRepository interface using in-memory storage
type MemoryTweetRepository struct {
	mu      sync.RWMutex
	tweets  map[string]*domain.Tweet   // Primary storage: tweetID -> Tweet
	byUser  map[string][]*domain.Tweet // Index by user: userID -> []Tweet (sorted by CreatedAt desc)
	logger  *utils.Logger
}

// NewMemoryTweetRepository creates a new in-memory tweet repository
func NewMemoryTweetRepository(logger *utils.Logger) *MemoryTweetRepository {
	return &MemoryTweetRepository{
		tweets: make(map[string]*domain.Tweet),
		byUser: make(map[string][]*domain.Tweet),
		logger: logger,
	}
}

// Create stores a new tweet in the repository
func (r *MemoryTweetRepository) Create(tweet *domain.Tweet) error {
	if tweet == nil {
		return domain.ErrInvalidTweetID
	}

	// Validate the tweet before storing
	if err := tweet.IsValid(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if tweet ID already exists
	if _, exists := r.tweets[tweet.ID]; exists {
		r.logger.Warn("Attempted to create tweet with duplicate ID: %s", tweet.ID)
		return domain.ErrDuplicateEntry
	}

	// Store in primary map
	r.tweets[tweet.ID] = tweet

	// Update user index - insert in sorted order (newest first)
	userTweets := r.byUser[tweet.UserID]
	
	// Find insertion point to maintain sorted order
	insertIndex := 0
	for i, existingTweet := range userTweets {
		if tweet.CreatedAt.After(existingTweet.CreatedAt) {
			insertIndex = i
			break
		}
		insertIndex = i + 1
	}

	// Insert tweet at the correct position
	userTweets = append(userTweets, nil)
	copy(userTweets[insertIndex+1:], userTweets[insertIndex:])
	userTweets[insertIndex] = tweet
	r.byUser[tweet.UserID] = userTweets

	r.logger.Debug("Created tweet %s for user %s", tweet.ID, tweet.UserID)
	return nil
}

// GetByID retrieves a tweet by its unique identifier
func (r *MemoryTweetRepository) GetByID(id string) (*domain.Tweet, error) {
	if !utils.IsValidID(id) {
		return nil, domain.ErrInvalidTweetID
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	tweet, exists := r.tweets[id]
	if !exists {
		return nil, domain.ErrTweetNotFound
	}

	// Return a copy to prevent external modification
	tweetCopy := *tweet
	return &tweetCopy, nil
}

// GetByUserIDs retrieves tweets from multiple users, useful for timeline generation
func (r *MemoryTweetRepository) GetByUserIDs(userIDs []string, limit int) ([]*domain.Tweet, error) {
	if limit <= 0 {
		return nil, domain.ErrInvalidLimit
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	var allTweets []*domain.Tweet

	// Collect tweets from all specified users
	for _, userID := range userIDs {
		if userTweets, exists := r.byUser[userID]; exists {
			// Add all tweets from this user (already sorted by CreatedAt desc)
			for _, tweet := range userTweets {
				allTweets = append(allTweets, tweet)
			}
		}
	}

	// Sort all tweets by creation time (newest first)
	sort.Slice(allTweets, func(i, j int) bool {
		return allTweets[i].CreatedAt.After(allTweets[j].CreatedAt)
	})

	// Apply limit
	if len(allTweets) > limit {
		allTweets = allTweets[:limit]
	}

	// Return copies to prevent external modification
	result := make([]*domain.Tweet, len(allTweets))
	for i, tweet := range allTweets {
		tweetCopy := *tweet
		result[i] = &tweetCopy
	}

	r.logger.Debug("Retrieved %d tweets from %d users (limit: %d)", len(result), len(userIDs), limit)
	return result, nil
}

// GetByUserID retrieves tweets from a specific user
func (r *MemoryTweetRepository) GetByUserID(userID string, limit int) ([]*domain.Tweet, error) {
	if !utils.IsValidID(userID) {
		return nil, domain.ErrInvalidUserID
	}

	if limit <= 0 {
		return nil, domain.ErrInvalidLimit
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	userTweets, exists := r.byUser[userID]
	if !exists {
		// User has no tweets, return empty slice
		return []*domain.Tweet{}, nil
	}

	// Apply limit
	end := len(userTweets)
	if limit < end {
		end = limit
	}

	// Return copies to prevent external modification
	result := make([]*domain.Tweet, end)
	for i := 0; i < end; i++ {
		tweetCopy := *userTweets[i]
		result[i] = &tweetCopy
	}

	r.logger.Debug("Retrieved %d tweets for user %s (limit: %d)", len(result), userID, limit)
	return result, nil
}

// GetTweetCount returns the total number of tweets in the repository
func (r *MemoryTweetRepository) GetTweetCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.tweets)
}

// GetUserTweetCount returns the number of tweets for a specific user
func (r *MemoryTweetRepository) GetUserTweetCount(userID string) int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	userTweets, exists := r.byUser[userID]
	if !exists {
		return 0
	}
	return len(userTweets)
}
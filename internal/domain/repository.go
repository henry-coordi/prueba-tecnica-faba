package domain

// TweetRepository defines the interface for tweet data access operations
type TweetRepository interface {
	// Create stores a new tweet in the repository
	Create(tweet *Tweet) error
	
	// GetByID retrieves a tweet by its unique identifier
	GetByID(id string) (*Tweet, error)
	
	// GetByUserIDs retrieves tweets from multiple users, useful for timeline generation
	// Returns tweets sorted by creation time (most recent first), limited by the limit parameter
	GetByUserIDs(userIDs []string, limit int) ([]*Tweet, error)
	
	// GetByUserID retrieves tweets from a specific user
	// Returns tweets sorted by creation time (most recent first), limited by the limit parameter
	GetByUserID(userID string, limit int) ([]*Tweet, error)
}

// FollowRepository defines the interface for follow relationship data access operations
type FollowRepository interface {
	// Follow creates a new follow relationship between two users
	Follow(followerID, followingID string) error
	
	// Unfollow removes a follow relationship between two users
	Unfollow(followerID, followingID string) error
	
	// GetFollowing returns a list of user IDs that the given user is following
	GetFollowing(userID string) ([]string, error)
	
	// GetFollowers returns a list of user IDs that are following the given user
	GetFollowers(userID string) ([]string, error)
	
	// IsFollowing checks if followerID is following followingID
	IsFollowing(followerID, followingID string) (bool, error)
	
	// GetFollowCount returns the number of users following and followed by the given user
	GetFollowCount(userID string) (following int, followers int, err error)
}
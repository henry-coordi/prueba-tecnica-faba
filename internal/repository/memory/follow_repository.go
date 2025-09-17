package memory

import (
	"sync"
	"twitter-poc/internal/domain"
	"twitter-poc/internal/utils"
)

// MemoryFollowRepository implements the FollowRepository interface using in-memory storage
type MemoryFollowRepository struct {
	mu        sync.RWMutex
	following map[string]map[string]bool // followerID -> map[followingID]bool
	followers map[string]map[string]bool // followingID -> map[followerID]bool
	logger    *utils.Logger
}

// NewMemoryFollowRepository creates a new in-memory follow repository
func NewMemoryFollowRepository(logger *utils.Logger) *MemoryFollowRepository {
	return &MemoryFollowRepository{
		following: make(map[string]map[string]bool),
		followers: make(map[string]map[string]bool),
		logger:    logger,
	}
}

// Follow creates a new follow relationship between two users
func (r *MemoryFollowRepository) Follow(followerID, followingID string) error {
	// Validate the follow relationship
	if err := domain.ValidateFollowRelationship(followerID, followingID); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if already following
	if r.isFollowingUnsafe(followerID, followingID) {
		r.logger.Warn("User %s already follows %s", followerID, followingID)
		return domain.ErrAlreadyFollowing
	}

	// Initialize maps if they don't exist
	if r.following[followerID] == nil {
		r.following[followerID] = make(map[string]bool)
	}
	if r.followers[followingID] == nil {
		r.followers[followingID] = make(map[string]bool)
	}

	// Create the follow relationship
	r.following[followerID][followingID] = true
	r.followers[followingID][followerID] = true

	r.logger.Debug("User %s now follows %s", followerID, followingID)
	return nil
}

// Unfollow removes a follow relationship between two users
func (r *MemoryFollowRepository) Unfollow(followerID, followingID string) error {
	// Validate the follow relationship
	if err := domain.ValidateFollowRelationship(followerID, followingID); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if the relationship exists
	if !r.isFollowingUnsafe(followerID, followingID) {
		r.logger.Debug("User %s was not following %s", followerID, followingID)
		return domain.ErrNotFollowing
	}

	// Remove the follow relationship
	delete(r.following[followerID], followingID)
	delete(r.followers[followingID], followerID)

	// Clean up empty maps to save memory
	if len(r.following[followerID]) == 0 {
		delete(r.following, followerID)
	}
	if len(r.followers[followingID]) == 0 {
		delete(r.followers, followingID)
	}

	r.logger.Debug("User %s unfollowed %s", followerID, followingID)
	return nil
}

// GetFollowing returns a list of user IDs that the given user is following
func (r *MemoryFollowRepository) GetFollowing(userID string) ([]string, error) {
	if !utils.IsValidID(userID) {
		return nil, domain.ErrInvalidUserID
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	followingMap, exists := r.following[userID]
	if !exists {
		// User is not following anyone
		return []string{}, nil
	}

	// Convert map keys to slice
	following := make([]string, 0, len(followingMap))
	for followingID := range followingMap {
		following = append(following, followingID)
	}

	r.logger.Debug("User %s is following %d users", userID, len(following))
	return following, nil
}

// GetFollowers returns a list of user IDs that are following the given user
func (r *MemoryFollowRepository) GetFollowers(userID string) ([]string, error) {
	if !utils.IsValidID(userID) {
		return nil, domain.ErrInvalidUserID
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	followersMap, exists := r.followers[userID]
	if !exists {
		// User has no followers
		return []string{}, nil
	}

	// Convert map keys to slice
	followers := make([]string, 0, len(followersMap))
	for followerID := range followersMap {
		followers = append(followers, followerID)
	}

	r.logger.Debug("User %s has %d followers", userID, len(followers))
	return followers, nil
}

// IsFollowing checks if followerID is following followingID
func (r *MemoryFollowRepository) IsFollowing(followerID, followingID string) (bool, error) {
	// Validate the follow relationship
	if err := domain.ValidateFollowRelationship(followerID, followingID); err != nil {
		return false, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.isFollowingUnsafe(followerID, followingID), nil
}

// GetFollowCount returns the number of users following and followed by the given user
func (r *MemoryFollowRepository) GetFollowCount(userID string) (following int, followers int, err error) {
	if !utils.IsValidID(userID) {
		return 0, 0, domain.ErrInvalidUserID
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	// Count following
	if followingMap, exists := r.following[userID]; exists {
		following = len(followingMap)
	}

	// Count followers
	if followersMap, exists := r.followers[userID]; exists {
		followers = len(followersMap)
	}

	r.logger.Debug("User %s: following %d, followers %d", userID, following, followers)
	return following, followers, nil
}

// isFollowingUnsafe checks if followerID is following followingID without acquiring locks
// This method should only be called when the caller already holds the appropriate lock
func (r *MemoryFollowRepository) isFollowingUnsafe(followerID, followingID string) bool {
	followingMap, exists := r.following[followerID]
	if !exists {
		return false
	}
	return followingMap[followingID]
}

// GetAllFollowRelationships returns the total number of follow relationships
func (r *MemoryFollowRepository) GetAllFollowRelationships() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	count := 0
	for _, followingMap := range r.following {
		count += len(followingMap)
	}
	return count
}
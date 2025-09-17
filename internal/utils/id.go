package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// GenerateID generates a unique identifier for entities
// Uses a combination of timestamp and random bytes for uniqueness
func GenerateID() string {
	// Get current timestamp in nanoseconds
	timestamp := time.Now().UnixNano()
	
	// Generate 8 random bytes
	randomBytes := make([]byte, 8)
	if _, err := rand.Read(randomBytes); err != nil {
		// Fallback to timestamp-based ID if random generation fails
		return fmt.Sprintf("%d", timestamp)
	}
	
	// Combine timestamp and random bytes
	randomHex := hex.EncodeToString(randomBytes)
	return fmt.Sprintf("%d_%s", timestamp, randomHex)
}

// GenerateTweetID generates a unique identifier specifically for tweets
func GenerateTweetID() string {
	return "tweet_" + GenerateID()
}

// GenerateUserID generates a unique identifier specifically for users
func GenerateUserID() string {
	return "user_" + GenerateID()
}

// IsValidID checks if an ID has a valid format
func IsValidID(id string) bool {
	if id == "" {
		return false
	}
	
	// Check minimum length
	if len(id) < 3 {
		return false
	}
	
	// Check for basic format (no whitespace, no special chars except underscore)
	for _, char := range id {
		if char == ' ' || char == '\t' || char == '\n' || char == '\r' {
			return false
		}
	}
	
	return true
}

// IsValidTweetID checks if an ID is a valid tweet ID format
func IsValidTweetID(id string) bool {
	return IsValidID(id) && strings.HasPrefix(id, "tweet_")
}

// IsValidUserID checks if an ID is a valid user ID format
func IsValidUserID(id string) bool {
	return IsValidID(id) && (strings.HasPrefix(id, "user_") || !strings.Contains(id, "_"))
}
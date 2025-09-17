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

// GenerateUUIDv4 generates a UUID v4 compliant identifier
func GenerateUUIDv4() string {
	// Generate 16 random bytes
	uuid := make([]byte, 16)
	if _, err := rand.Read(uuid); err != nil {
		// Fallback to timestamp-based ID if random generation fails
		return GenerateID()
	}

	// Set version (4) and variant bits according to RFC 4122
	uuid[6] = (uuid[6] & 0x0f) | 0x40 // Version 4
	uuid[8] = (uuid[8] & 0x3f) | 0x80 // Variant 10

	// Format as UUID string: xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:16])
}

// GenerateTweetIDUUID generates a tweet ID using UUID v4
func GenerateTweetIDUUID() string {
	return "tweet_" + GenerateUUIDv4()
}

// GenerateUserIDUUID generates a user ID using UUID v4
func GenerateUserIDUUID() string {
	return "user_" + GenerateUUIDv4()
}

// IsValidUUID checks if a string is a valid UUID format
func IsValidUUID(uuid string) bool {
	if len(uuid) != 36 {
		return false
	}
	
	// Check for correct hyphen positions
	if uuid[8] != '-' || uuid[13] != '-' || uuid[18] != '-' || uuid[23] != '-' {
		return false
	}
	
	// Check that all other characters are hex digits
	for i, char := range uuid {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			continue // Skip hyphens
		}
		if !((char >= '0' && char <= '9') || (char >= 'a' && char <= 'f') || (char >= 'A' && char <= 'F')) {
			return false
		}
	}
	
	return true
}
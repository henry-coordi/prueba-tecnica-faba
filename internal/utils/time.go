package utils

import (
	"fmt"
	"time"
)

// GetCurrentTime returns the current time in UTC
func GetCurrentTime() time.Time {
	return time.Now().UTC()
}

// FormatTimestamp formats a time.Time to a standard string format
func FormatTimestamp(t time.Time) string {
	return t.Format(time.RFC3339)
}

// ParseTimestamp parses a timestamp string in RFC3339 format
func ParseTimestamp(timestamp string) (time.Time, error) {
	return time.Parse(time.RFC3339, timestamp)
}

// IsValidTimestamp checks if a timestamp is valid (not zero and not in the future)
func IsValidTimestamp(t time.Time) bool {
	if t.IsZero() {
		return false
	}
	
	// Allow some tolerance for clock skew (5 minutes)
	maxAllowedTime := GetCurrentTime().Add(5 * time.Minute)
	return t.Before(maxAllowedTime) || t.Equal(maxAllowedTime)
}

// TimeAgo returns a human-readable string describing how long ago the time was
func TimeAgo(t time.Time) string {
	now := GetCurrentTime()
	duration := now.Sub(t)
	
	if duration < time.Minute {
		return "just now"
	}
	
	if duration < time.Hour {
		minutes := int(duration.Minutes())
		if minutes == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", minutes)
	}
	
	if duration < 24*time.Hour {
		hours := int(duration.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	}
	
	days := int(duration.Hours() / 24)
	if days == 1 {
		return "1 day ago"
	}
	return fmt.Sprintf("%d days ago", days)
}

// StartOfDay returns the start of the day (00:00:00) for the given time
func StartOfDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, t.Location())
}

// EndOfDay returns the end of the day (23:59:59.999999999) for the given time
func EndOfDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 23, 59, 59, 999999999, t.Location())
}
package utils

import (
	"time"
)

func Now() time.Time {
	return time.Now().UTC()
}

func FormatRFC3339(t time.Time) string {
	return t.Format(time.RFC3339)
}

func ParseRFC3339(timeStr string) (time.Time, error) {
	return time.Parse(time.RFC3339, timeStr)
}

func IsValidTimestamp(t time.Time) bool {
	return !t.IsZero() && t.Before(time.Now().UTC().Add(time.Minute))
}

func SortTweetsByTimestamp(tweets []interface{ GetCreatedAt() time.Time }) {
	for i := 0; i < len(tweets)-1; i++ {
		for j := 0; j < len(tweets)-i-1; j++ {
			if tweets[j].GetCreatedAt().Before(tweets[j+1].GetCreatedAt()) {
				tweets[j], tweets[j+1] = tweets[j+1], tweets[j]
			}
		}
	}
}
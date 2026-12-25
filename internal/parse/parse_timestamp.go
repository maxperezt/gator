package parse

import (
	"fmt"
	"time"
)

// Parse a string representation of a timestamp and returns a UTC timestamp
func ParseTimestamp(timestamp string) (time.Time, error) {

	validLayouts := [2]string{time.Layout, time.RFC1123Z}
	for _, layout := range validLayouts {
		parsedTimestamp, err := time.Parse(layout, timestamp)
		if err != nil {
			continue
		}
		return parsedTimestamp.UTC(), nil
	}

	return time.Time{}, fmt.Errorf("timestamp %s is of an unsupported format", timestamp)
}

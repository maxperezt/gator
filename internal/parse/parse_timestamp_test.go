package parse

import (
	"testing"
)

func TestParseTimestamp(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Layout",
			input:    "01/02 03:04:05PM '06 -0700",
			expected: "2006-01-02 22:04:05 +0000 UTC",
		},
		{
			name:     "RFC1123Z",
			input:    "Fri, 25 Dec 2026 10:06:01 +0000",
			expected: "2026-12-25 10:06:01 +0000 UTC",
		},
		{
			name:     "RFC1123",
			input:    "Mon, 21 Jan 2013 00:00:00 GMT",
			expected: "2013-01-21 00:00:00 +0000 UTC",
		},
	}

	for _, c := range cases {
		actual, _ := ParseTimestamp(c.input)
		if actual.String() != c.expected {
			t.Errorf("%s expected %s, got %s", c.name, c.expected, &actual)
		}
	}
}

func TestParseTimestampUnsupportedLayout(t *testing.T) {
	badLayout := "Jan _2 15:04:05"
	timestamp, err := ParseTimestamp(badLayout)
	if err == nil {
		t.Errorf("%s didn't return an error: %v", badLayout, timestamp)
	}
}

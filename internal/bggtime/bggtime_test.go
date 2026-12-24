package bggtime

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFormat(t *testing.T) {
	tests := []struct {
		name     string
		time     time.Time
		expected string
	}{
		{"winter is UTC-6", time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC), "2025-01-15 04:30:00"},
		{"summer is UTC-5", time.Date(2025, 7, 1, 12, 0, 0, 0, time.UTC), "2025-07-01 07:00:00"},
		{"the date can change", time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), "2024-12-31 18:00:00"},
		{"the input zone does not matter", time.Date(2025, 7, 1, 21, 0, 0, 0, time.FixedZone("JST", 9*60*60)), "2025-07-01 07:00:00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, Format(tt.time))
			assert.Equal(t, tt.expected, tt.time.In(embeddedLocation()).Format(layout), "embedded data should agree")
		})
	}
}

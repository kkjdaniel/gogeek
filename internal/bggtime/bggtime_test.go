package bggtime

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// noDatabase stands in for a system without a time zone database.
func noDatabase(string) (*time.Location, error) {
	return nil, errors.New("unknown time zone")
}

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

	embedded := loadLocation(noDatabase, zoneData)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, Format(tt.time))
			assert.Equal(t, tt.expected, tt.time.In(embedded).Format(layout), "embedded data should agree")
		})
	}
}

func TestLoadLocation_PrefersSystemDatabase(t *testing.T) {
	system := time.FixedZone("system", 0)
	loc := loadLocation(func(name string) (*time.Location, error) {
		assert.Equal(t, "America/Chicago", name)
		return system, nil
	}, zoneData)
	assert.Same(t, system, loc)
}

func TestLoadLocation_InvalidEmbeddedData(t *testing.T) {
	assert.Panics(t, func() { loadLocation(noDatabase, []byte("not zone data")) })
}

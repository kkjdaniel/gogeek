// Package bggtime converts times to the zone BGG reads them in.
package bggtime

import (
	_ "embed"
	"fmt"
	"sync"
	"time"
)

const (
	zoneName = "America/Chicago"
	layout   = "2006-01-02 15:04:05"
)

// zoneData is America/Chicago from Go's copy of the IANA time zone database.
// It keeps the conversion working where the system has no database, as is
// common on Windows and in minimal containers, at a fraction of the size of
// importing time/tzdata.
//
//go:embed chicago.tzdata
var zoneData []byte

// location returns BGG's time zone.
var location = sync.OnceValue(func() *time.Location {
	return loadLocation(time.LoadLocation, zoneData)
})

// loadLocation loads the zone from the system's database, which may hold rules
// newer than the embedded copy, and falls back to that copy without one.
func loadLocation(fromSystem func(name string) (*time.Location, error), embedded []byte) *time.Location {
	if loc, err := fromSystem(zoneName); err == nil {
		return loc
	}
	loc, err := time.LoadLocationFromTZData(zoneName, embedded)
	if err != nil {
		panic(fmt.Sprintf("bggtime: embedded time zone data is invalid: %v", err))
	}
	return loc
}

// Format returns t as the date and time that BGG's filters expect: US Central
// time, following daylight saving, with no offset.
func Format(t time.Time) string {
	return t.In(location()).Format(layout)
}

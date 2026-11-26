// Package tz loads time zones the way the JavaScript runtime's Intl API does:
// IANA names are matched case-insensitively, the ISO 8601 offset forms are
// accepted, and the Factory zone is not.
package tz

import (
	"strings"
	"sync"
	"time"

	// The embedded database keeps binaries working on machines without a
	// system zoneinfo directory.
	_ "time/tzdata"
)

var (
	mu      sync.RWMutex
	byLower map[string]string
	fixedM  map[string]*time.Location
	canonic map[string]*time.Location
)

func init() {
	byLower = make(map[string]string, len(zoneNames))
	for _, name := range zoneNames {
		byLower[strings.ToLower(name)] = name
	}
	fixedM = map[string]*time.Location{}
	canonic = map[string]*time.Location{}
}

// Load returns the location for an IANA time zone name or an ISO 8601 offset
// form ("+05:00", "-0830", "+05"), mirroring what Intl.DateTimeFormat accepts.
func Load(name string) (*time.Location, bool) {
	if loc, ok := loadFixed(name); ok {
		return loc, true
	}
	mu.RLock()
	canonical, ok := byLower[strings.ToLower(name)]
	mu.RUnlock()
	if !ok {
		return nil, false
	}
	mu.RLock()
	loc := canonic[canonical]
	mu.RUnlock()
	if loc != nil {
		return loc, true
	}
	loc, err := time.LoadLocation(canonical)
	if err != nil {
		return nil, false
	}
	mu.Lock()
	canonic[canonical] = loc
	mu.Unlock()
	return loc, true
}

// loadFixed parses the "+HH", "+HHMM" and "+HH:MM" offset forms ICU accepts.
func loadFixed(name string) (*time.Location, bool) {
	if len(name) < 3 {
		return nil, false
	}
	sign := name[0]
	if sign != '+' && sign != '-' {
		return nil, false
	}
	digits := name[1:]
	colon := strings.Contains(digits, ":")
	if strings.Count(digits, ":") > 1 {
		return nil, false
	}
	if colon {
		parts := strings.Split(digits, ":")
		if len(parts[0]) != 2 || len(parts[1]) != 2 {
			return nil, false
		}
	} else if len(digits) != 2 && len(digits) != 4 {
		return nil, false
	}
	hour, ok := twoDigits(digits[0:2])
	if !ok {
		return nil, false
	}
	minute := 0
	if colon {
		minute, ok = twoDigits(digits[3:5])
	} else if len(digits) == 4 {
		minute, ok = twoDigits(digits[2:4])
	}
	if !ok || hour > 23 || minute > 59 {
		return nil, false
	}
	seconds := hour*3600 + minute*60
	if sign == '-' {
		seconds = -seconds
	}
	mu.RLock()
	loc := fixedM[name]
	mu.RUnlock()
	if loc != nil {
		return loc, true
	}
	loc = time.FixedZone(name, seconds)
	mu.Lock()
	fixedM[name] = loc
	mu.Unlock()
	return loc, true
}

func twoDigits(s string) (int, bool) {
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

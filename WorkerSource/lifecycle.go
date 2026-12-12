package main

import (
	"strings"
	"time"
)

const sessionGrace = 12 * time.Second

func isWoWImage(name string) bool {
	switch strings.ToLower(name) {
	case "wow.exe", "wowflashwindow.exe", "wow-64.exe":
		return true
	}
	return false
}

// A session starts on the first visible game window. A brief absence of
// windows (e.g. display mode changes) does not end it.
type sessionState struct {
	active       bool
	missingSince time.Time
}

func (s *sessionState) update(now time.Time, present bool) (started, ended bool) {
	if present {
		s.missingSince = time.Time{}
		if !s.active {
			s.active = true
			return true, false
		}
		return false, false
	}
	if !s.active {
		return false, false
	}
	if s.missingSince.IsZero() {
		s.missingSince = now
		return false, false
	}
	if now.Sub(s.missingSince) >= sessionGrace {
		s.active = false
		s.missingSince = time.Time{}
		return false, true
	}
	return false, false
}

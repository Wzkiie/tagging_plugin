//go:build !wasip1

package main

import (
	"testing"
	"time"
)

func TestRetry(t *testing.T) {
	s := settings{RetryDays: 7}
	day := 24 * time.Hour
	if w := retryWait(s, "k", false); w != 7*day-6*time.Hour {
		t.Errorf("kurz: %v", w)
	}
	if w := retryWait(s, "k", true); w < 28*day-6*time.Hour || w > 35*day {
		t.Errorf("lang: %v", w)
	}
	old := fileState{Tried: 1000}
	if !old.waiting(1000+6*86400, s) || old.waiting(1000+8*86400, s) {
		t.Error("alter Eintrag ohne Until")
	}
	cur := fileState{Until: 5000, Rules: matchRules}
	if !cur.waiting(4000, s) || cur.waiting(6000, s) || cur.waiting(4000, settings{}) {
		t.Error("Eintrag mit Until")
	}
	for album, want := range map[string]bool{"": true, "  ": true, "[Unknown Album]": true, "+": false, "+++": false, "÷": false} {
		if albumMissing(album) != want {
			t.Errorf("albumMissing(%q) != %v", album, want)
		}
	}
}

package controllers

import (
	"testing"

	"github.com/seeseasdk/go_hotstring_v3/data/models"
)

func TestTriggerCleanup(t *testing.T) {
	for _, tc := range []struct {
		name, buffer   string
		korean, number bool
		backspaces     int
		addEnter       bool
	}{
		{"Hangul fa leaves the preceding text alone", "fa", true, false, 2, false},
		{"English fa", "fa", false, false, 3, true},
		{"Hangul f5 keeps existing cleanup", "f5", true, false, 3, false},
		{"English f5", "f5", false, false, 3, true},
		{"Hangul Ctrl+7", "fa", true, true, 2, false},
		{"English Ctrl+7", "fa", false, true, 2, false},
		{"Unmatched input", "qqqq", true, false, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := NewHotstringController(NewChannelController())
			c.buffer = tc.buffer
			out := c.processBuffer(false, true, tc.number)
			spaces, enter := triggerCleanup(out, tc.korean)
			if spaces != tc.backspaces || enter != tc.addEnter {
				t.Fatalf("cleanup = (%d backspaces, Enter %t); want (%d, %t)", spaces, enter, tc.backspaces, tc.addEnter)
			}
		})
	}
}

func TestTriggerCleanupPreservesSafetyLimit(t *testing.T) {
	out := models.NewOutputStuff(21, "", "", "", nil, "", "", "")
	out.SetTriggerEndsInLetter(true)
	got, _ := triggerCleanup(out, true)
	if got != 20 {
		t.Fatalf("want 20 backspaces after Korean correction, got %d", got)
	}
	out.SetDeleteHostring(100)
	got, _ = triggerCleanup(out, true)
	if got != 20 {
		t.Fatalf("want a 20-backspace limit, got %d", got)
	}
}

package controllers

import (
	"slices"
	"testing"
	"unicode/utf16"

	"github.com/seeseasdk/go_hotstring_v3/data/hotstrings"
)

func TestSimpleDictionariesUseSharedCleanup(t *testing.T) {
	for _, tc := range []struct {
		keys, hangul string
		orderCode    bool
	}{
		{"dd", "ㅇㅇ", false},
		{"l4l", "ㅣ4ㅣ", false},
		{"c23fr", "ㅊ23ㄺ", false},
		{"pf", "ㅔㄹ", true},
		{"cvbm", "ㅊ퓨ㅡ", true},
		{"spknl", "네ㅏㅟ", true},
	} {
		t.Run(tc.keys, func(t *testing.T) {
			c := NewHotstringController(NewChannelController())
			c.buffer = tc.keys
			out := c.processBuffer(false, true, false)
			if out.GetErrorMsg() != "" || out.GetTriggerText() != tc.keys {
				t.Fatalf("configured key %q did not dispatch", tc.keys)
			}
			if tc.orderCode {
				if want := hotstrings.K_SIMPLE_CODE[tc.keys]; !slices.Contains(out.GetOrderCode(), want) {
					t.Fatal("existing SimpleCode output changed")
				}
			} else if out.GetSimpleText() != hotstrings.K_Simples[tc.keys].GetText() {
				t.Fatal("existing Simple text changed")
			}
			if got := triggerCleanup(out, inputModeNonKoreanLayout); got != len(tc.keys) {
				t.Errorf("English cleanup = %d; want %d", got, len(tc.keys))
			}
			visible := utf16.Encode([]rune(tc.hangul))
			if got := triggerCleanup(out, inputModeHangul); got != len(visible)+1 {
				t.Errorf("Hangul cleanup = %d; want %d with a newline", got, len(visible)+1)
			}
			for _, newline := range []int{0, 1, 2} {
				got, ok := confirmedTriggerBackspaces(tc.keys, visible, newline)
				want := len(visible)
				if newline != 0 {
					want++
				}
				if !ok || got != want {
					t.Errorf("observed Hangul with newline=%d: got %d,%t; want %d,true", newline, got, ok, want)
				}
			}
		})
	}
}

func TestAllConfiguredSimpleKeysHavePredictableHangulSurface(t *testing.T) {
	assertKey := func(key string) {
		// Pure number shortcuts do not undergo Hangul composition.
		hasLetter := false
		for _, r := range key {
			hasLetter = hasLetter || r >= 'a' && r <= 'z'
		}
		if hasLetter {
			if rendered, ok := renderedDubeolsikShortcut(key); !ok || len(rendered) == 0 || len(rendered) > len(key) {
				t.Errorf("cannot count rendered text for %q", key)
			}
		}
	}
	for key := range hotstrings.K_Simples {
		assertKey(key)
	}
	for key := range hotstrings.K_SIMPLE_CODE {
		assertKey(key)
	}
}

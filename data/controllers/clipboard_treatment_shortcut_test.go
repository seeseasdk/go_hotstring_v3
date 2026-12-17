package controllers

import (
	"strings"
	"testing"
)

func TestClipboardTreatmentShortcutRouting(t *testing.T) {
	for _, tt := range []struct {
		ctrl, shift bool
		raw         uint16
		want        clipboardTreatmentShortcut
	}{
		{true, false, 191, clipboardTreatmentConvertCR},
		{true, false, 111, clipboardTreatmentConvertCR},
		{true, true, 191, clipboardTreatmentNone},
		{true, false, 106, clipboardTreatmentStandard},
		{true, true, 56, clipboardTreatmentStandard},
		{true, false, 56, clipboardTreatmentNone},
		{true, false, 190, clipboardTreatmentNone},
		{false, false, 191, clipboardTreatmentNone},
	} {
		if got := clipboardTreatmentShortcutFor(tt.ctrl, tt.shift, tt.raw); got != tt.want {
			t.Errorf("%+v: got %v", tt, got)
		}
	}
}

func TestClipboardTreatmentFocusRadial(t *testing.T) {
	for _, tt := range []struct {
		name, input, want string
	}{
		{"example", "e) focus on Lt. shoulder\n    radial on Lt. TPZ", "cr) Lt. shoulder, Lt. TPZ"},
		{"dated Windows selection", "2026-12-17 e) focus on Lt. shoulder\r\n    radial on Lt. TPZ\r\n    f/u) 2026-12-21\r\n", "2026-12-17 cr) Lt. shoulder, Lt. TPZ\r\n    f/u) 2026-12-21\r\n"},
		{"two entries and multiple radial lines", "  e) focus on A\n    radial on B\n    radial on C\nc) D\ne) focus on E\n", "  cr) A, B, C\nc) D\ncr) E\n"},
		{"rendered chart with extra sites", "2026-12-17 e) focus on Lt. A\n" + strings.Repeat(" ", 33) + "Rt. B\n" + strings.Repeat(" ", 20) + "radial on Lt. C\n" + strings.Repeat(" ", 33) + "Rt. D", "2026-12-17 cr) Lt. A, Rt. B, Lt. C, Rt. D"},
		{"rendered specific text with extra sites", "e) focus on Lt. A\n                Rt. B\n   radial on Lt. C\n                Rt. D\n", "cr) Lt. A, Rt. B, Lt. C, Rt. D\n"},
		{"unrelated indented text", "e) focus on A\n    radial on B\n                Note: Keep this", "cr) A, B\n                Note: Keep this"},
		{"preserve other entries and standalone radial", "ef) radial on A\n    radial on B\n\ne) other text\n    radial on C\ncr) D", "ef) radial on A\n    radial on B\n\ne) other text\n    radial on C\ncr) D"},
		{"do not remove a malformed continuation", "e) focus on A\n    radial on  \nc) B", "cr) A\n    radial on  \nc) B"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := clipboardTreatmentConvertCR.prepare(tt.input); got != tt.want {
				t.Errorf("Ctrl+/ got %q; want %q", got, tt.want)
			}
			if got := clipboardTreatmentStandard.prepare(tt.input); got != tt.input {
				t.Errorf("Ctrl+* altered input: %q", got)
			}
		})
	}
}

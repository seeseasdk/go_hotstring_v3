package controllers

import (
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/seeseasdk/go_hotstring_v3/data/models"
)

func TestTriggerCleanup(t *testing.T) {
	for _, tc := range []struct {
		name, buffer string
		mode         inputMode
		number       bool
		backspaces   int
		addEnter     bool
	}{
		{"Hangul fa leaves the preceding text alone", "fa", inputModeHangul, false, 2, false},
		{"Hangul ff, ㄹㄹ plus newline", "ff", inputModeHangul, false, 3, false},
		{"Hangul fc, ㄹㅊ plus newline", "fc", inputModeHangul, false, 3, false},
		{"Hangul fo, 래 plus newline", "fo", inputModeHangul, false, 2, false},
		{"English fc unchanged", "fc", inputModeNonKoreanLayout, false, 3, true},
		{"Hangul ff with numeric trigger still skips Enter", "ff", inputModeHangul, true, 2, false},
		{"Unknown mode ff stays conservative", "ff", inputModeUnknown, false, 2, false},
		{"English ff retains existing cleanup", "ff", inputModeNonKoreanLayout, false, 3, true},
		{"Korean IME in Latin mode", "fa", inputModeKoreanLatin, false, 3, false},
		{"IME unavailable falls back conservatively", "fa", inputModeUnknown, false, 2, false},
		{"English fa", "fa", inputModeNonKoreanLayout, false, 3, true},
		{"Hangul f5 keeps existing cleanup", "f5", inputModeHangul, false, 3, false},
		{"English f5", "f5", inputModeNonKoreanLayout, false, 3, true},
		{"Hangul Ctrl+7", "fa", inputModeHangul, true, 2, false},
		{"English Ctrl+7", "fa", inputModeNonKoreanLayout, true, 2, false},
		{"Unmatched input", "qqqq", inputModeHangul, false, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := NewHotstringController(NewChannelController())
			c.buffer = tc.buffer
			out := c.processBuffer(false, true, tc.number)
			spaces, enter := triggerCleanup(out, tc.mode)
			if spaces != tc.backspaces || enter != tc.addEnter {
				t.Fatalf("cleanup = (%d backspaces, Enter %t); want (%d, %t)", spaces, enter, tc.backspaces, tc.addEnter)
			}
		})
	}
}

func TestTriggerCleanupPreservesSafetyLimit(t *testing.T) {
	out := models.NewOutputStuff(21, "", "", "", nil, "", "", "")
	out.SetTriggerEndsInLetter(true)
	got, _ := triggerCleanup(out, inputModeHangul)
	if got != 20 {
		t.Fatalf("want 20 backspaces after Korean correction, got %d", got)
	}
	out.SetDeleteHostring(100)
	got, _ = triggerCleanup(out, inputModeHangul)
	if got != 20 {
		t.Fatalf("want a 20-backspace limit, got %d", got)
	}
}

func TestKoreanConversionMode(t *testing.T) {
	for _, tc := range []struct {
		flags uintptr
		ok    bool
		want  inputMode
	}{
		{0, true, inputModeKoreanLatin},
		{0x08, true, inputModeKoreanLatin},
		{0x01, true, inputModeHangul},
		{0x09, true, inputModeHangul},
		{0, false, inputModeUnknown},
		{0x01, false, inputModeUnknown},
	} {
		if got := koreanConversionMode(tc.flags, tc.ok); got != tc.want {
			t.Errorf("flags=%#x ok=%t: got %v, want %v", tc.flags, tc.ok, got, tc.want)
		}
	}
}

func TestConfirmedLatinBackspaces(t *testing.T) {
	for _, tc := range []struct {
		trigger, text     string
		breakUnits, count int
		ok                bool
	}{
		{"fa", "keep this fa", 0, 2, true},
		{"fa", "keep this fa", 1, 3, true},
		{"fa", "keep this fa", 2, 3, true},
		{"fa", "keep this FA", 2, 3, true},
		{"fa", "앞 문장 FA", 0, 2, true},
		{"fa", "keep this ㄻ", 0, 0, false},
		{"fa", "keep this fa ", 0, 0, false},
		{"fa", "keep this a", 0, 0, false},
		{"fa", "keep this fa", 3, 0, false},
	} {
		got, ok := confirmedLatinBackspaces(tc.trigger, utf16.Encode([]rune(tc.text)), tc.breakUnits)
		if got != tc.count || ok != tc.ok {
			t.Errorf("text %q, break %d: got (%d, %t), want (%d, %t)", tc.text, tc.breakUnits, got, ok, tc.count, tc.ok)
		}
	}
}

func TestFollowUpFAWithBothKeysInBuffer(t *testing.T) {
	c := NewHotstringController(NewChannelController())
	c.buffer = "fa"
	out := c.processBuffer(false, true, false)
	if out.GetTriggerText() != "fa" || !strings.Contains(out.GetSimpleText(), "f/u) ") {
		t.Fatal("both fa keys must match before insertion")
	}
	c.treatments = models.NewTreatments()
	c.buffer = "a"
	out = c.processBuffer(false, true, false)
	if out.GetTriggerText() != "" || strings.Contains(out.GetSimpleText(), "f/u) ") {
		t.Fatal("a by itself must not match the fa follow-up")
	}
}

func TestMixedHangulFollowUpCleanup(t *testing.T) {
	for _, buffer := range []string{"f5f", "f6m"} {
		out := models.NewOutputStuff(len(buffer)+1, "", "", "", nil, "", "", "")
		out.SetTriggerText(buffer)
		out.SetTriggerEndsInLetter(true)
		for _, mode := range []inputMode{inputModeHangul, inputModeUnknown} {
			got, addEnter := triggerCleanup(out, mode)
			if got != 4 || addEnter {
				t.Fatalf("%q mode %v: got (%d, %t), want (4, false)", buffer, mode, got, addEnter)
			}
		}
	}
}

func TestConfirmedMixedHangulTrigger(t *testing.T) {
	for _, tc := range []struct {
		trigger, text    string
		breakUnits, want int
	}{
		{"f5f", "keep ㄹ5ㄹ", 2, 4},
		{"f6m", "keep ㄹ6ㅡ", 1, 4},
		{"f6m", "keep ㄹ6ㅡ", 0, 3},
		{"f6m", "keep ㄹ6ㅁ", 1, 0},
		{"fa", "keep ㄻ", 0, 1},
		{"fa", "ㄻ", 2, 2},
		{"fc", "keep ㄹㅊ", 0, 2},
		{"fc", "keep ㄹㅊ", 1, 3},
		{"fc", "keep ㄹ", 1, 0},
		{"fc", "keep ㄹㅁ", 1, 0},
		{"fo", "래", 0, 1},
		{"fo", "래", 2, 2},
		{"fo", "keep 러", 2, 0},
		{"l4l", "keep ㅣ4ㅣ", 1, 4},
	} {
		got, ok := confirmedTriggerBackspaces(tc.trigger, utf16.Encode([]rune(tc.text)), tc.breakUnits)
		if got != tc.want || ok != (tc.want != 0) {
			t.Errorf("%s: got (%d, %t), want %d", tc.trigger, got, ok, tc.want)
		}
	}
}

func TestFollowUpSixMonthsUsesFullMixedHangulCleanup(t *testing.T) {
	c := NewHotstringController(NewChannelController())
	c.buffer = "f6m"
	out := c.processBuffer(false, true, false)
	if out.GetTriggerText() != "f6m" || !strings.Contains(out.GetSimpleText(), "f/u) ") {
		t.Fatal("existing six-month trigger must still match")
	}
	if got, addEnter := triggerCleanup(out, inputModeHangul); got != 4 || addEnter {
		t.Fatalf("got (%d, %t), want (4, false)", got, addEnter)
	}
}

func TestFollowUpRepeatedHangulCleanup(t *testing.T) {
	c := NewHotstringController(NewChannelController())
	c.buffer = "ff"
	out := c.processBuffer(false, true, false)
	if out.GetTriggerText() != "ff" || out.GetDeleteHostring() != 3 ||
		!strings.Contains(out.GetSimpleText(), "f/u) ") {
		t.Fatal("both f keys must match the existing follow-up trigger")
	}

	for _, tc := range []struct {
		text             string
		breakUnits, want int
	}{
		{"KEEP:ㄹㄹ", 0, 2},
		{"KEEP:ㄹㄹ", 1, 3},
		{"KEEP:ㄹㄹ", 2, 3},
		{"KEEP:ㄹㄹ", 3, 0},
		{"KEEP:ㄹ", 1, 0},
		{"KEEP:ㄻ", 1, 0},
		{"KEEP:ㄹㄹ ", 1, 0},
		{"KEEP:ff", 0, 2},
		{"KEEP:ff", 2, 3},
	} {
		got, ok := confirmedTriggerBackspaces(out.GetTriggerText(), utf16.Encode([]rune(tc.text)), tc.breakUnits)
		if got != tc.want || ok != (tc.want != 0) {
			t.Errorf("text %q, break %d: got (%d, %t), want %d", tc.text, tc.breakUnits, got, ok, tc.want)
		}
	}
}

func TestRenderedDubeolsikShortcut(t *testing.T) {
	for _, tc := range []struct {
		keys, want string
	}{
		{"fa", "ㄻ"}, {"ff", "ㄹㄹ"}, {"fc", "ㄹㅊ"}, {"fo", "래"},
		{"hk", "ㅘ"}, {"rk", "가"}, {"fc4fo", "ㄹㅊ4래"}, {"l4l", "ㅣ4ㅣ"},
		{"rks", ""}, {"a/b", ""}, {"42", ""}, {"", ""},
	} {
		got, ok := renderedDubeolsikShortcut(tc.keys)
		if ok != (tc.want != "") || ok && string(got) != tc.want {
			t.Errorf("%q: got %q, %t; want %q", tc.keys, string(got), ok, tc.want)
		}
	}
}

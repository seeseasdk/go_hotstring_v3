package controllers

import (
	"testing"
	"time"
)

func TestNumberedClipboardDispatch(t *testing.T) {
	now := time.Date(2026, 12, 27, 14, 0, 0, 0, time.FixedZone("KST", 9*60*60))
	withFollowUp := "2026-12-20 e) focus on A\r\n    radial on B\r\n    f/u) old\r\n"
	for _, tc := range []struct {
		name, selection        string
		days                   int
		safe, cutOK            bool
		wantCut, wantHotstring bool
		wantChart              string
	}{
		{"clipboard seven days", withFollowUp, 7, true, true, true, false, "e) focus on A\n    radial on B\n    f/u) 2027-01-03"},
		{"clipboard zero", withFollowUp, 0, true, true, true, false, "e) focus on A\n    radial on B\n    f/u) 오실수 있는 날"},
		{"clipboard Ctrl+1", withFollowUp, 1, true, true, true, false, "e) focus on A\n    radial on B\n    f/u) 전화예약"},
		{"clipboard Ctrl+2", withFollowUp, 2, true, true, true, false, "e) focus on A\n    radial on B\n    f/u) 아프실때 재방문"},
		{"date before marker", "2026-12-20 f/u) \r\n", 7, true, true, true, false, "f/u) 2027-01-03"},
		{"selection without follow-up", "e) focus on A\n    radial on B", 7, true, true, false, true, ""},
		{"inline mention is not a follow-up field", "Note: f/u) was discussed", 7, true, true, false, true, ""},
		{"no fresh selection", "", 7, true, true, false, true, ""},
		{"focus changed", withFollowUp, 7, false, true, false, false, ""},
		{"unverified cut", withFollowUp, 7, true, false, true, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var didCut, didHotstring bool
			var chart string
			followUpShortcut{days: tc.days}.dispatch(now,
				func() (string, bool) { return tc.selection, tc.safe },
				func(text string) bool {
					didCut = true
					if text != tc.selection {
						t.Fatal("cut should verify the selected text")
					}
					return tc.cutOK
				},
				func(text, output string) {
					if text != tc.selection {
						t.Fatal("clipboard parser must receive the original text")
					}
					chart = output
				},
				func() { didHotstring = true },
			)
			if didCut != tc.wantCut || didHotstring != tc.wantHotstring || chart != tc.wantChart {
				t.Fatalf("got cut=%t hotstring=%t chart=%q", didCut, didHotstring, chart)
			}
		})
	}
}

func TestDefaultClipboardFollowUpRemainsWeekdayBased(t *testing.T) {
	for _, tc := range []struct {
		day  int
		want string
	}{
		{21, "2026-12-24"}, // Monday + 3
		{24, "2026-12-28"}, // Thursday + 4
	} {
		now := time.Date(2026, 12, tc.day, 0, 0, 0, 0, time.UTC)
		if got := buildClipboardChartTextAt("2026-12-20 sample\r\n    f/u) old\r\n", now); got != "sample\n    f/u) "+tc.want {
			t.Errorf("day %d: got %q", tc.day, got)
		}
	}
}

func TestNumberedClipboardQueuesOriginalTreatmentsAndOneUpdatedChart(t *testing.T) {
	channels := NewChannelController()
	now := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	input := "c) example\n    f/u) 2026-12-20"
	followUpShortcut{days: 7}.dispatch(now,
		func() (string, bool) { return input, true },
		func(text string) bool { return text == input },
		channels.queueClipboardTreatment,
		func() { t.Fatal("unexpected hotstring fallback") },
	)
	if len(channels.InputChan) != 3 {
		t.Fatal("expected the same three messages as Ctrl+*")
	}
	chart := <-channels.InputChan
	parse := <-channels.InputChan
	flush := <-channels.InputChan
	if chart.Do != "SetClipboardChartText" || chart.Object != "c) example\n    f/u) 2026-12-24" ||
		parse.Do != "AddClipboardMemo" || parse.Object != input ||
		flush.Do != "FlushTreatments" || flush.Object != nil {
		t.Fatal("expected updated chart, original selection, and a clipboard flush")
	}
}

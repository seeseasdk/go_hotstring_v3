package controllers

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/seeseasdk/go_hotstring_v3/data/models"
)

func TestNumberFollowUpShortcut(t *testing.T) {
	for day := 0; day <= 9; day++ {
		for _, raw := range []uint16{uint16('0' + day), uint16(96 + day)} {
			trigger, ok := numberFollowUpShortcut(raw)
			if !ok || trigger.days != day {
				t.Errorf("raw=%d: got (%+v, %t), want %d days", raw, trigger, ok, day)
			}
		}
	}
	for _, raw := range []uint16{13, 47, 58, 95, 106} {
		if _, ok := numberFollowUpShortcut(raw); ok {
			t.Errorf("raw=%d must not map to a number", raw)
		}
	}
}

func TestFollowUpShortcutApply(t *testing.T) {
	today := time.Date(2026, 12, 28, 9, 0, 0, 0, time.Local)
	for _, tc := range []struct {
		name, chart, simple, wantChart, wantSimple string
		days, deleteCount                          int
		errorMsg                                   string
	}{
		{"keep chart text and override default", "chart\n  f/u) 2026-12-31\nwarning\n", "", "chart\n  f/u) 2027-01-04\nwarning\n", "", 7, 3, ""},
		{"Ctrl+0 replaces follow-up with flexible-date text", "", "f/u) 전화예약\n", "", "f/u) 오실수 있는 날\n", 0, 2, ""},
		{"Ctrl+1 replaces follow-up without changing the chart", "chart\n  f/u) old\n", "other", "chart\n  f/u) 전화예약\n", "other", 1, 3, ""},
		{"Ctrl+2 adds revisit note to simple output", "", "note", "", "note\nf/u) 아프실때 재방문\n", 2, 3, ""},
		{"Ctrl+3 still uses calendar days", "", "f/u) old", "", "f/u) 2026-12-31", 3, 2, ""},
		{"Ctrl+0 adds flexible date to the chart", "chart\n", "", "chart\nf/u) 오실수 있는 날\n", "", 0, 3, ""},
		{"append when chart has no follow-up", "chart\n", "other", "chart\nf/u) 2027-01-04\n", "other", 7, 3, ""},
		{"append when simple output has no follow-up", "", "note", "", "note\nf/u) 2027-01-04\n", 7, 3, ""},
		{"do nothing on unmatched input", "", "", "", "", 7, 0, ""},
		{"do not override duplicate cancellation", "f/u) 2026-12-31", "", "f/u) 2026-12-31", "", 7, 3, "duplicate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := models.NewOutputStuff(tc.deleteCount, tc.chart, "other field", "", []string{"unchanged"}, "", tc.simple, "5")
			out.SetErrorMsg(tc.errorMsg)
			followUpShortcut{days: tc.days}.apply(out, today)
			if out.GetChartText() != tc.wantChart || out.GetSimpleText() != tc.wantSimple {
				t.Errorf("got chart=%q simple=%q, want chart=%q simple=%q", out.GetChartText(), out.GetSimpleText(), tc.wantChart, tc.wantSimple)
			}
			if out.GetSpecificText() != "other field" || out.GetDrug() != "5" || !reflect.DeepEqual(out.GetOrderCode(), []string{"unchanged"}) {
				t.Fatalf("shortcut changed non-follow-up fields")
			}
		})
	}
}

func TestNumberAndEnterFlushUseSameHotstring(t *testing.T) {
	for _, tc := range []struct{ buffer, before, after string }{
		{"f5", "f/u)", "f/u) 2027-01-04"},
		{"p7", "PRS 7", "PRS 7\nf/u) 2027-01-04"},
	} {
		t.Run(tc.buffer, func(t *testing.T) {
			c := NewHotstringController(NewChannelController())
			c.buffer = tc.buffer
			enter := c.processBuffer(false, true, false)
			c.treatments = models.NewTreatments()
			number := c.processBuffer(false, true, true)
			(followUpShortcut{days: 7}).apply(number, time.Date(2026, 12, 28, 9, 0, 0, 0, time.Local))

			if enter.GetSkipTriggerEnter() || enter.GetDeleteHostring() != len(tc.buffer)+1 || !strings.Contains(enter.GetSimpleText(), tc.before) {
				t.Fatalf("Ctrl+Enter changed: %s", enter.ToString())
			}
			if !number.GetSkipTriggerEnter() || number.GetDeleteHostring() != len(tc.buffer) || !strings.Contains(number.GetSimpleText(), tc.after) {
				t.Fatalf("Ctrl+7 did not preserve expansion and replace only the hotstring itself: %s", number.ToString())
			}
		})
	}
}

func TestNumberShortcutFromInputChannel(t *testing.T) {
	cc := NewChannelController()
	NewHotstringController(cc).Start()
	// Use the same messages that the keyboard listener sends, without pressing keys in any application.
	for _, r := range "f5" {
		cc.InputChan <- models.NewChannelStuff("InputController", "HotstringController", "AddChar", false, map[string]interface{}{"char": r})
	}
	trigger, _ := numberFollowUpShortcut('7')
	before := time.Now()
	cc.InputChan <- models.NewChannelStuff("InputController", "HotstringController", "FlushTreatments", true, trigger)
	select {
	case msg := <-cc.OutputChan:
		out := msg.Object.(*models.OutputStuff)
		got := strings.TrimSpace(out.GetSimpleText())
		first := fmt.Sprintf("f/u) %s", before.AddDate(0, 0, 7).Format("2006-01-02"))
		last := fmt.Sprintf("f/u) %s", time.Now().AddDate(0, 0, 7).Format("2006-01-02"))
		if (got != first && got != last) || out.GetDeleteHostring() != 2 || !out.GetSkipTriggerEnter() {
			t.Fatalf("unexpected output: %s", out.ToString())
		}
	case <-time.After(time.Second):
		t.Fatal("numeric trigger did not flush")
	}
}

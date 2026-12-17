package controllers

import (
	"strings"
	"time"

	"github.com/seeseasdk/go_hotstring_v3/data/models"
)

// followUpShortcut is a keyboard flush that supplies an exact calendar-day offset or a flexible date.
type followUpShortcut struct {
	days int
}

func numberFollowUpShortcut(rawcode uint16) (followUpShortcut, bool) {
	switch {
	case rawcode >= '0' && rawcode <= '9':
		return followUpShortcut{days: int(rawcode - '0')}, true
	case rawcode >= 96 && rawcode <= 105: // VK_NUMPAD0 through VK_NUMPAD9
		return followUpShortcut{days: int(rawcode - 96)}, true
	default:
		return followUpShortcut{}, false
	}
}

func (s followUpShortcut) apply(output *models.OutputStuff, today time.Time) {
	// Don't insert on an empty, invalid or duplicate hotstring.
	if output.GetDeleteHostring() == 0 || output.GetErrorMsg() != "" {
		return
	}

	value := "오실수 있는 날"
	if s.days != 0 {
		value = today.AddDate(0, 0, s.days).Format("2006-01-02")
	}
	chart := output.GetChartText()
	simple := output.GetSimpleText()
	chartWithFollowUp, chartHasFollowUp := replaceFollowUpLine(chart, value)
	simpleWithFollowUp, simpleHasFollowUp := replaceFollowUpLine(simple, value)
	switch {
	case chartHasFollowUp || simpleHasFollowUp:
		output.SetChartText(chartWithFollowUp)
		output.SetSimpleText(simpleWithFollowUp)
	case chart != "":
		output.SetChartText(appendFollowUpLine(chart, value))
	case simple != "":
		output.SetSimpleText(appendFollowUpLine(simple, value))
	case len(output.GetOrderCode()) > 0 || output.GetDrugCode() != "" ||
		output.GetSpecificText() != "" || output.GetMx999Text() != "" || output.GetMemoText() != "":
		output.SetChartText(appendFollowUpLine("", value))
	}
}

func replaceFollowUpLine(text, value string) (string, bool) {
	lines := strings.Split(text, "\n")
	changed := false
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(trimmed, "f/u)") {
			indent := line[:len(line)-len(trimmed)]
			lines[i] = indent + "f/u) " + value
			if strings.HasSuffix(line, "\r") {
				lines[i] += "\r"
			}
			changed = true
		}
	}
	return strings.Join(lines, "\n"), changed
}

func appendFollowUpLine(text, value string) string {
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text + "f/u) " + value + "\n"
}

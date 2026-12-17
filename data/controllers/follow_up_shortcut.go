package controllers

import (
	"strings"
	"time"

	"github.com/seeseasdk/go_hotstring_v3/data/models"
)

// followUpShortcut is a keyboard flush that supplies an exact calendar-day offset.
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

	date := today.AddDate(0, 0, s.days).Format("2006-01-02")
	chart := output.GetChartText()
	simple := output.GetSimpleText()
	chartWithDate, chartHasFollowUp := replaceFollowUpLine(chart, date)
	simpleWithDate, simpleHasFollowUp := replaceFollowUpLine(simple, date)
	switch {
	case chartHasFollowUp || simpleHasFollowUp:
		output.SetChartText(chartWithDate)
		output.SetSimpleText(simpleWithDate)
	case chart != "":
		output.SetChartText(appendFollowUpLine(chart, date))
	case simple != "":
		output.SetSimpleText(appendFollowUpLine(simple, date))
	case len(output.GetOrderCode()) > 0 || output.GetDrugCode() != "" ||
		output.GetSpecificText() != "" || output.GetMx999Text() != "" || output.GetMemoText() != "":
		output.SetChartText(appendFollowUpLine("", date))
	}
}

func replaceFollowUpLine(text, date string) (string, bool) {
	lines := strings.Split(text, "\n")
	changed := false
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(trimmed, "f/u)") {
			indent := line[:len(line)-len(trimmed)]
			lines[i] = indent + "f/u) " + date
			if strings.HasSuffix(line, "\r") {
				lines[i] += "\r"
			}
			changed = true
		}
	}
	return strings.Join(lines, "\n"), changed
}

func appendFollowUpLine(text, date string) string {
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text + "f/u) " + date + "\n"
}

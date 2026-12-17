package controllers

import (
	"regexp"
	"strings"
	"time"

	"github.com/seeseasdk/go_hotstring_v3/data/models"
)

type clipboardTreatmentShortcut uint8

const (
	clipboardTreatmentNone clipboardTreatmentShortcut = iota
	clipboardTreatmentStandard
	clipboardTreatmentConvertCR
)

func clipboardTreatmentShortcutFor(ctrl, shift bool, rawcode uint16) clipboardTreatmentShortcut {
	if !ctrl {
		return clipboardTreatmentNone
	}
	switch {
	case rawcode == 106 || (shift && rawcode == 56): // VK_MULTIPLY or Shift+8
		return clipboardTreatmentStandard
	case !shift && (rawcode == 191 || rawcode == 111): // VK_OEM_2 or VK_DIVIDE
		return clipboardTreatmentConvertCR
	default:
		return clipboardTreatmentNone
	}
}

func (s clipboardTreatmentShortcut) label() string {
	if s == clipboardTreatmentConvertCR {
		return "Ctrl+/"
	}
	return "Ctrl+*"
}

func (s clipboardTreatmentShortcut) prepare(text string) string {
	if s != clipboardTreatmentConvertCR {
		return text
	}
	return collapseClipboardFocusRadial(text)
}

var (
	clipboardBareSite   = regexp.MustCompile(`(?i)^(?:Lt\.|Rt\.|Both)[ \t]+\S.*$`)
	clipboardFocusLine  = regexp.MustCompile("^([ \t]*(?:[0-9]{4}-[0-9]{2}-[0-9]{2}[ \t]+)?)e\\)[ \t]+focus[ \t]+on[ \t]+(.+)$")
	clipboardRadialLine = regexp.MustCompile("^[ \t]*radial[ \t]+on[ \t]+(.+)$")
)

// collapseClipboardFocusRadial rewrites only e) focus blocks, retaining the
// optional date and indentation and leaving unrelated entries unchanged.
func collapseClipboardFocusRadial(text string) string {
	lines := strings.Split(text, "\n")
	result := make([]string, 0, len(lines))
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		focus := clipboardFocusLine.FindStringSubmatch(strings.TrimSuffix(line, "\r"))
		if len(focus) == 0 || strings.TrimSpace(focus[2]) == "" {
			result = append(result, line)
			continue
		}
		sites := []string{strings.TrimSpace(focus[2])}
		for i+1 < len(lines) {
			next := strings.TrimSuffix(lines[i+1], "\r")
			radial := clipboardRadialLine.FindStringSubmatch(next)
			if len(radial) != 0 && strings.TrimSpace(radial[1]) != "" {
				sites = append(sites, strings.TrimSpace(radial[1]))
				i++
				continue
			}
			// The chart renderer indents extra sites by prefix width + 22;
			// the specific-text renderer uses 16 spaces without a prefix.
			site := strings.TrimLeft(next, " ")
			indent := len(next) - len(site)
			if (indent == len(focus[1])+22 || (focus[1] == "" && indent == 16)) &&
				clipboardBareSite.MatchString(site) {
				sites = append(sites, strings.TrimSpace(site))
				i++
				continue
			}
			break
		}
		converted := focus[1] + "cr) " + strings.Join(sites, ", ")
		if strings.HasSuffix(lines[i], "\r") {
			converted += "\r"
		}
		result = append(result, converted)
	}
	return strings.Join(result, "\n")
}

func (c *ChannelController) queueClipboardTreatment(text, chartText string) {
	if chartText != "" {
		c.InputChan <- models.NewChannelStuff("InputController", "HotstringController", "SetClipboardChartText", true, chartText)
	}
	c.InputChan <- models.NewChannelStuff("InputController", "HotstringController", "AddClipboardMemo", true, text)
	c.InputChan <- models.NewChannelStuff("InputController", "HotstringController", "FlushTreatments", true, nil)
}

var clipboardChartDatePrefix = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}\s+`)

func normalizedClipboardChartText(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	result := make([]string, 0, len(lines))
	for _, line := range lines {
		stripped := clipboardChartDatePrefix.ReplaceAllString(line, "")
		if strings.TrimSpace(stripped) != "" {
			result = append(result, stripped)
		}
	}
	return strings.Join(result, "\n")
}

// buildClipboardChartText preserves the weekday-based Ctrl+* and Ctrl+/ rule.
func buildClipboardChartText(text string) string {
	return buildClipboardChartTextAt(text, time.Now())
}

func buildClipboardChartTextAt(text string, now time.Time) string {
	daysToAdd := 4
	switch now.Weekday() {
	case time.Monday, time.Tuesday, time.Wednesday:
		daysToAdd = 3
	}
	value := now.AddDate(0, 0, daysToAdd).Format("2006-01-02")
	lines := strings.Split(normalizedClipboardChartText(text), "\n")
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(trimmed, "f/u) ") {
			lines[i] = line[:len(line)-len(trimmed)] + "f/u) " + value
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

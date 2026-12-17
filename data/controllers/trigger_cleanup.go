package controllers

import "github.com/seeseasdk/go_hotstring_v3/data/models"

type inputMode uint8

const (
	inputModeUnknown inputMode = iota
	inputModeNonKoreanLayout
	inputModeKoreanLatin
	inputModeHangul
)

const imeCModeNative = 0x0001

func koreanConversionMode(conversion uintptr, ok bool) inputMode {
	if !ok {
		return inputModeUnknown
	}
	if conversion&imeCModeNative != 0 {
		return inputModeHangul
	}
	return inputModeKoreanLatin
}

func triggerCleanup(output *models.OutputStuff, mode inputMode) (backspaces int, addEnter bool) {
	backspaces = output.GetDeleteHostring()
	if backspaces == 0 || output.GetSkipTriggerEnter() {
		return min(backspaces, 20), false
	}
	if mode == inputModeNonKoreanLayout {
		// Non-Korean layouts retain the existing synthetic Enter behavior.
		return min(backspaces, 20), true
	}
	// The Korean layout stays selected when switching from Hangul to the IME's
	// Latin mode. In Latin mode retain the full legacy count; only a letter-
	// ending Hangul composition can use up Enter without a newline.
	// If mode detection fails, prefer leaving a character to erasing earlier text.
	if output.GetTriggerEndsInLetter() && (mode == inputModeHangul || mode == inputModeUnknown) {
		backspaces--
	}
	return min(backspaces, 20), false
}

func (m inputMode) String() string {
	switch m {
	case inputModeNonKoreanLayout:
		return "non-Korean layout"
	case inputModeKoreanLatin:
		return "Korean IME Latin"
	case inputModeHangul:
		return "Hangul"
	default:
		return "unknown"
	}
}

// confirmedLatinBackspaces handles only an exact case-insensitive ASCII match.
// A CRLF occupies two UTF-16 positions but one Backspace in an edit control.
func confirmedLatinBackspaces(trigger string, textBeforeCaret []uint16, lineBreakUnits int) (int, bool) {
	if len(trigger) == 0 || len(trigger) > len(textBeforeCaret) || lineBreakUnits < 0 || lineBreakUnits > 2 {
		return 0, false
	}
	suffix := textBeforeCaret[len(textBeforeCaret)-len(trigger):]
	for i := range len(trigger) {
		got, want := suffix[i], uint16(trigger[i])
		if got >= 'A' && got <= 'Z' {
			got += 'a' - 'A'
		}
		if got != want || want > 0x7f {
			return 0, false
		}
	}
	count := len(trigger)
	if lineBreakUnits > 0 {
		count++
	}
	if count > 20 {
		return 0, false
	}
	return count, true
}

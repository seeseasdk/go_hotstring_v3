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
	// Numbers split Hangul composition. If the last Hangul character is
	// isolated by digits, use the full Ctrl+Enter count just like f5.
	// The actual visible suffix, when available, still takes precedence.
	trigger := output.GetTriggerText()
	// The chart's Hangul fallback for the exact ff shortcut needs all
	// three Backspaces. The caller still prefers an observed caret suffix
	// over this fallback, and an unknown IME keeps the conservative count.
	exactRepeatedRieul := mode == inputModeHangul && trigger == "ff"
	if output.GetTriggerEndsInLetter() &&
		(mode == inputModeHangul || mode == inputModeUnknown) &&
		!isIsolatedHangulDigitTrigger(trigger) && !exactRepeatedRieul {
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

// matchableHangulDigitTrigger only maps isolated Dubeolsik jamo separated by
// digits. Consecutive letters can compose into syllables and are not guessed.
func matchableHangulDigitTrigger(trigger string, suffix []uint16) bool {
	if !isIsolatedHangulDigitTrigger(trigger) || len(suffix) != len(trigger) {
		return false
	}
	keyToJamo := [...]rune{
		'ㅁ', 'ㅠ', 'ㅊ', 'ㅇ', 'ㄷ', 'ㄹ', 'ㅎ', 'ㅗ', 'ㅑ', 'ㅓ', 'ㅏ', 'ㅣ', 'ㅡ',
		'ㅜ', 'ㅐ', 'ㅔ', 'ㅂ', 'ㄱ', 'ㄴ', 'ㅅ', 'ㅕ', 'ㅍ', 'ㅈ', 'ㅌ', 'ㅛ', 'ㅋ',
	}
	for i := range len(trigger) {
		want := uint16(trigger[i])
		if trigger[i] >= 'a' && trigger[i] <= 'z' {
			want = uint16(keyToJamo[trigger[i]-'a'])
		}
		if suffix[i] != want {
			return false
		}
	}
	return true
}

func isIsolatedHangulDigitTrigger(trigger string) bool {
	hasDigit, hasLetter, previousLetter := false, false, false
	for _, key := range trigger {
		switch {
		case key >= '0' && key <= '9':
			hasDigit, previousLetter = true, false
		case key >= 'a' && key <= 'z':
			if previousLetter {
				return false
			}
			hasLetter, previousLetter = true, true
		default:
			return false
		}
	}
	return hasDigit && hasLetter
}

func confirmedTriggerBackspaces(trigger string, textBeforeCaret []uint16, lineBreakUnits int) (int, bool) {
	if count, ok := confirmedLatinBackspaces(trigger, textBeforeCaret, lineBreakUnits); ok {
		return count, true
	}
	if len(trigger) > len(textBeforeCaret) || lineBreakUnits < 0 || lineBreakUnits > 2 {
		return 0, false
	}
	suffix := textBeforeCaret[len(textBeforeCaret)-len(trigger):]
	// The Dubeolsik follow-up shortcut ff can appear as two separate ㄹ.
	// Count an extra Backspace only for an observed line break; a blind
	// adjustment could delete text before the shortcut in another control.
	repeatedRieul := trigger == "ff" && suffix[0] == 'ㄹ' && suffix[1] == 'ㄹ'
	if !repeatedRieul && !matchableHangulDigitTrigger(trigger, suffix) {
		return 0, false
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

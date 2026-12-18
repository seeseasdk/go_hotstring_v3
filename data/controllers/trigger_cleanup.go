package controllers

import (
	"slices"

	"github.com/seeseasdk/go_hotstring_v3/data/models"
)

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
	// In the confirmed Hangul mode, count the rendered characters plus
	// the newline the chart inserts for Ctrl+Enter. The Windows caller
	// prefers the actual text and newline whenever it can read them.
	trigger := output.GetTriggerText()
	if mode == inputModeHangul && len(trigger) >= 2 && backspaces == len(trigger)+1 {
		if rendered, ok := renderedDubeolsikShortcut(trigger); ok {
			return min(len(rendered)+1, 20), false
		}
	}
	// Preserve the existing conservative fallback for unfamiliar sequences
	// or unknown IMEs. Korean IME Latin mode does not use this adjustment.
	if output.GetTriggerEndsInLetter() &&
		(mode == inputModeHangul || mode == inputModeUnknown) &&
		!isIsolatedHangulDigitTrigger(trigger) {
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

var dubeolsikKeyToJamo = [...]rune{
	'ㅁ', 'ㅠ', 'ㅊ', 'ㅇ', 'ㄷ', 'ㄹ', 'ㅎ', 'ㅗ', 'ㅑ', 'ㅓ', 'ㅏ', 'ㅣ', 'ㅡ',
	'ㅜ', 'ㅐ', 'ㅔ', 'ㅂ', 'ㄱ', 'ㄴ', 'ㅅ', 'ㅕ', 'ㅍ', 'ㅈ', 'ㅌ', 'ㅛ', 'ㅋ',
}

// These pairs can share one display character instead of staying two jamo.
var dubeolsikJamoPairs = map[string]rune{
	"ㄱㅅ": 'ㄳ', "ㄴㅈ": 'ㄵ', "ㄴㅎ": 'ㄶ', "ㄹㄱ": 'ㄺ', "ㄹㅁ": 'ㄻ',
	"ㄹㅂ": 'ㄼ', "ㄹㅅ": 'ㄽ', "ㄹㅌ": 'ㄾ', "ㄹㅍ": 'ㄿ', "ㄹㅎ": 'ㅀ', "ㅂㅅ": 'ㅄ',
	"ㅗㅏ": 'ㅘ', "ㅗㅐ": 'ㅙ', "ㅗㅣ": 'ㅚ', "ㅜㅓ": 'ㅝ', "ㅜㅔ": 'ㅞ', "ㅜㅣ": 'ㅟ', "ㅡㅣ": 'ㅢ',
}

// renderedDubeolsikShortcut recognizes one- and two-key Hangul groups
// separated by digits. Longer composition chains can move a final consonant
// to the next syllable; leave those on the legacy path instead of guessing.
func renderedDubeolsikShortcut(trigger string) ([]rune, bool) {
	const leading = "ㄱㄲㄴㄷㄸㄹㅁㅂㅃㅅㅆㅇㅈㅉㅊㅋㅌㅍㅎ"
	const vowels = "ㅏㅐㅑㅒㅓㅔㅕㅖㅗㅘㅙㅚㅛㅜㅝㅞㅟㅠㅡㅢㅣ"

	var rendered []rune
	hasLetter := false
	for i := 0; i < len(trigger); {
		key := trigger[i]
		switch {
		case key >= '0' && key <= '9':
			rendered = append(rendered, rune(key))
			i++
		case key >= 'a' && key <= 'z':
			hasLetter = true
			first := dubeolsikKeyToJamo[key-'a']
			i++
			if i == len(trigger) || trigger[i] < 'a' || trigger[i] > 'z' {
				rendered = append(rendered, first)
				continue
			}
			second := dubeolsikKeyToJamo[trigger[i]-'a']
			i++
			if i < len(trigger) && trigger[i] >= 'a' && trigger[i] <= 'z' {
				return nil, false
			}
			l := slices.Index([]rune(leading), first)
			v := slices.Index([]rune(vowels), second)
			combined := dubeolsikJamoPairs[string([]rune{first, second})]
			switch {
			case l >= 0 && v >= 0:
				// Unicode Hangul syllable with no final consonant.
				rendered = append(rendered, rune(0xAC00+(l*21+v)*28))
			case combined != 0:
				rendered = append(rendered, combined)
			default:
				rendered = append(rendered, first, second)
			}
		default:
			return nil, false
		}
	}
	return rendered, hasLetter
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
	if lineBreakUnits < 0 || lineBreakUnits > 2 {
		return 0, false
	}
	rendered, ok := renderedDubeolsikShortcut(trigger)
	if !ok || len(rendered) > len(textBeforeCaret) {
		return 0, false
	}
	suffix := textBeforeCaret[len(textBeforeCaret)-len(rendered):]
	for i, ch := range rendered {
		if suffix[i] != uint16(ch) {
			return 0, false
		}
	}
	count := len(rendered)
	if lineBreakUnits > 0 {
		count++
	}
	if count > 20 {
		return 0, false
	}
	return count, true
}

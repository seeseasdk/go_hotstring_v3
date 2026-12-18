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

func triggerCleanup(output *models.OutputStuff, mode inputMode) int {
	backspaces := output.GetDeleteHostring()
	if backspaces == 0 || output.GetSkipTriggerEnter() {
		return min(backspaces, 20)
	}
	if mode == inputModeNonKoreanLayout {
		// The legacy raw count reserves one slot for Ctrl+Enter. In the
		// English-layout fallback there is no newline: do not inject one.
		return min(backspaces-1, 20)
	}
	// In the confirmed Hangul mode, count the rendered characters plus
	// the newline the chart inserts for Ctrl+Enter. The Windows caller
	// prefers the actual text and newline whenever it can read them.
	trigger := output.GetTriggerText()
	if mode == inputModeHangul && len(trigger) >= 2 && backspaces == len(trigger)+1 {
		if rendered, ok := renderedDubeolsikShortcut(trigger); ok {
			return min(len(rendered)+1, 20)
		}
	}
	// Preserve the existing conservative fallback for unfamiliar sequences
	// or unknown IMEs. Korean IME Latin mode does not use this adjustment.
	if output.GetTriggerEndsInLetter() &&
		(mode == inputModeHangul || mode == inputModeUnknown) &&
		!isIsolatedHangulDigitTrigger(trigger) {
		backspaces--
	}
	return min(backspaces, 20)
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

var (
	hangulLeading = []rune("ㄱㄲㄴㄷㄸㄹㅁㅂㅃㅅㅆㅇㅈㅉㅊㅋㅌㅍㅎ")
	hangulVowels  = []rune("ㅏㅐㅑㅒㅓㅔㅕㅖㅗㅘㅙㅚㅛㅜㅝㅞㅟㅠㅡㅢㅣ")
	hangulFinals  = []rune("\x00ㄱㄲㄳㄴㄵㄶㄷㄹㄺㄻㄼㄽㄾㄿㅀㅁㅂㅄㅅㅆㅇㅈㅊㅋㅌㅍㅎ")
)

func indexHangulJamo(set []rune, ch rune) int {
	if ch == 0 {
		return -1
	}
	return slices.Index(set, ch)
}

func joinHangulJamo(a, b rune, set []rune) rune {
	pair := dubeolsikJamoPairs[string([]rune{a, b})]
	if indexHangulJamo(set, pair) >= 0 {
		return pair
	}
	return 0
}

// renderedDubeolsikShortcut predicts the committed text from the unshifted
// two-set key buffer. It is shared by literal, SimpleCode and other hotstrings.
func renderedDubeolsikShortcut(trigger string) ([]rune, bool) {
	keys := make([]rune, 0, len(trigger))
	hasLetter := false
	for _, key := range trigger {
		switch {
		case key >= 'a' && key <= 'z':
			hasLetter = true
			keys = append(keys, dubeolsikKeyToJamo[key-'a'])
		case key >= '0' && key <= '9':
			keys = append(keys, key)
		default:
			return nil, false
		}
	}
	if !hasLetter {
		return nil, false
	}
	at := func(i int) rune {
		if i < len(keys) {
			return keys[i]
		}
		return 0
	}

	rendered := make([]rune, 0, len(keys))
	for i := 0; i < len(keys); {
		first, second := keys[i], at(i+1)
		lead := indexHangulJamo(hangulLeading, first)
		vowel := indexHangulJamo(hangulVowels, second)
		if lead >= 0 && vowel >= 0 {
			i += 2
			if joined := joinHangulJamo(second, at(i), hangulVowels); joined != 0 {
				vowel = indexHangulJamo(hangulVowels, joined)
				i++
			}
			final := 0
			// If a vowel follows a consonant, that consonant starts the
			// next syllable. The same rule applies to the second consonant
			// in a possible double final.
			if consonant := indexHangulJamo(hangulFinals, at(i)); consonant > 0 &&
				indexHangulJamo(hangulVowels, at(i+1)) < 0 {
				final = consonant
				if joined := joinHangulJamo(at(i), at(i+1), hangulFinals); joined != 0 &&
					indexHangulJamo(hangulVowels, at(i+2)) < 0 {
					final = indexHangulJamo(hangulFinals, joined)
					i++
				}
				i++
			}
			rendered = append(rendered, rune(0xAC00+(lead*21+vowel)*28+final))
			continue
		}

		if joined := joinHangulJamo(first, second, hangulVowels); joined != 0 {
			rendered = append(rendered, joined)
			i += 2
		} else if joined := joinHangulJamo(first, second, hangulFinals); joined != 0 &&
			indexHangulJamo(hangulVowels, at(i+2)) < 0 {
			rendered = append(rendered, joined)
			i += 2
		} else {
			rendered = append(rendered, first)
			i++
		}
	}
	return rendered, true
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

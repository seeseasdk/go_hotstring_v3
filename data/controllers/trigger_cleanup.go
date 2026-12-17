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

package controllers

import "github.com/seeseasdk/go_hotstring_v3/data/models"

func triggerCleanup(output *models.OutputStuff, koreanLayout bool) (backspaces int, addEnter bool) {
	backspaces = output.GetDeleteHostring()
	if backspaces == 0 || output.GetSkipTriggerEnter() {
		return min(backspaces, 20), false
	}
	if !koreanLayout {
		// Preserve the existing English Ctrl+Enter behavior.
		return min(backspaces, 20), true
	}
	if output.GetTriggerEndsInLetter() {
		// For a letter-ending Hangul composition (e.g. fa typed as ㄹ/ㅁ),
		// Ctrl+Enter can finish composition without leaving an extra newline.
		// Digit-ending shortcuts such as f5 retain the existing cleanup.
		backspaces--
	}
	return min(backspaces, 20), false
}

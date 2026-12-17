package controllers

import (
	"strings"
	"syscall"
	"unsafe"
)

var (
	imeGetClassName    = imeUser32.NewProc("GetClassNameW")
	imeIsWindowUnicode = imeUser32.NewProc("IsWindowUnicode")
)

const (
	emGetSel       = 0x00B0
	emLineIndex    = 0x00BB
	emLineLength   = 0x00C1
	emGetLine      = 0x00C4
	emLineFromChar = 0x00C9
)

// observedLatinTriggerCleanup reads only a bounded portion of the caret's
// line (or previous line after Enter). It never alters the selection or
// clipboard, and falls back when the control or the exact suffix is unknown.
func observedLatinTriggerCleanup(trigger string) (int, bool) {
	if len(trigger) == 0 || len(trigger) > 19 {
		return 0, false
	}
	top, _, _ := imeGetForegroundWindow.Call()
	if top == 0 {
		return 0, false
	}
	thread, _, _ := imeGetWindowThreadProcessID.Call(top, 0)
	if thread == 0 {
		return 0, false
	}
	var info guiThreadInfo
	info.size = uint32(unsafe.Sizeof(info))
	if ok, _, _ := imeGetGUIThreadInfo.Call(thread, uintptr(unsafe.Pointer(&info))); ok == 0 || info.focus == 0 {
		return 0, false
	}
	window := info.focus
	if unicode, _, _ := imeIsWindowUnicode.Call(window); unicode == 0 {
		return 0, false
	}

	var class [64]uint16
	n, _, _ := imeGetClassName.Call(window, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
	if n == 0 {
		return 0, false
	}
	switch strings.ToLower(syscall.UTF16ToString(class[:])) {
	case "edit", "richedit20w", "richedit50w", "tedit", "tmemo", "trichedit":
	default:
		return 0, false
	}

	var start, end uint32
	var ignored uintptr
	okSelection, _, _ := imeSendMessageTimeout.Call(window, emGetSel, uintptr(unsafe.Pointer(&start)),
		uintptr(unsafe.Pointer(&end)), 0x0022, 20, uintptr(unsafe.Pointer(&ignored)))
	if okSelection == 0 || start != end || start == 0 {
		return 0, false
	}
	caret := int(start)
	line, ok := queryEdit(window, emLineFromChar, uintptr(caret), nil)
	if !ok || line < 0 {
		return 0, false
	}
	lineStart, ok := queryEdit(window, emLineIndex, uintptr(line), nil)
	if !ok || lineStart < 0 || lineStart > caret {
		return 0, false
	}

	prefixLen := caret - lineStart
	breakUnits := 0
	if prefixLen == 0 && line > 0 {
		line--
		prevStart, ok := queryEdit(window, emLineIndex, uintptr(line), nil)
		if !ok || prevStart < 0 || prevStart >= caret {
			return 0, false
		}
		prefixLen, ok = queryEdit(window, emLineLength, uintptr(prevStart), nil)
		if !ok {
			return 0, false
		}
		breakUnits = caret - prevStart - prefixLen
		if breakUnits != 1 && breakUnits != 2 { // not a real line break (e.g. word wrap)
			return 0, false
		}
	}

	// EM_GETLINE requires its capacity in the first WORD of the output buffer.
	// Read at most the text before the caret, never the full document.
	var buf [2048]uint16
	if prefixLen < len(trigger) || prefixLen > len(buf) {
		return 0, false
	}
	buf[0] = uint16(prefixLen)
	read, ok := queryEdit(window, emGetLine, uintptr(line), unsafe.Pointer(&buf[0]))
	if !ok || read != prefixLen {
		return 0, false
	}
	return confirmedLatinBackspaces(trigger, buf[:read], breakUnits)
}

func queryEdit(window uintptr, message, wParam uintptr, lParam unsafe.Pointer) (result int, ok bool) {
	var value uintptr
	success, _, _ := imeSendMessageTimeout.Call(window, message, wParam, uintptr(lParam), 0x0022, 20,
		uintptr(unsafe.Pointer(&value)))
	return int(int32(value)), success != 0
}

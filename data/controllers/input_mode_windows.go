package controllers

import (
	"syscall"
	"unsafe"
)

var (
	imeUser32                   = syscall.NewLazyDLL("user32.dll")
	imm32                       = syscall.NewLazyDLL("imm32.dll")
	imeGetForegroundWindow      = imeUser32.NewProc("GetForegroundWindow")
	imeGetWindowThreadProcessID = imeUser32.NewProc("GetWindowThreadProcessId")
	imeGetKeyboardLayout        = imeUser32.NewProc("GetKeyboardLayout")
	imeGetGUIThreadInfo         = imeUser32.NewProc("GetGUIThreadInfo")
	imeSendMessageTimeout       = imeUser32.NewProc("SendMessageTimeoutW")
	imeGetDefaultWindow         = imm32.NewProc("ImmGetDefaultIMEWnd")
)

// guiThreadInfo matches the Windows GUITHREADINFO layout on 32- and 64-bit builds.
type guiThreadInfo struct {
	size, flags                               uint32
	active, focus, capture, menu, move, caret uintptr
	caretRect                                 [4]int32
}

func foregroundInputMode() inputMode {
	const (
		langIDKorean         = 0x0412
		wmIMEControl         = 0x0283
		imcGetConversionMode = 0x0001
		smtoAbortIfHung      = 0x0002
		smtoErrorOnExit      = 0x0020
	)
	window, _, _ := imeGetForegroundWindow.Call()
	if window == 0 {
		return inputModeUnknown
	}
	thread, _, _ := imeGetWindowThreadProcessID.Call(window, 0)
	if thread == 0 {
		return inputModeUnknown
	}
	layout, _, _ := imeGetKeyboardLayout.Call(thread)
	if layout == 0 {
		return inputModeUnknown
	}
	if uint16(layout) != langIDKorean {
		return inputModeNonKoreanLayout
	}

	var info guiThreadInfo
	info.size = uint32(unsafe.Sizeof(info))
	if ok, _, _ := imeGetGUIThreadInfo.Call(thread, uintptr(unsafe.Pointer(&info))); ok != 0 && info.focus != 0 {
		window = info.focus
	}
	imeWindow, _, _ := imeGetDefaultWindow.Call(window)
	if imeWindow == 0 {
		return inputModeUnknown
	}

	var conversion uintptr
	ok, _, _ := imeSendMessageTimeout.Call(imeWindow, wmIMEControl, imcGetConversionMode, 0,
		smtoAbortIfHung|smtoErrorOnExit, 50, uintptr(unsafe.Pointer(&conversion)))
	return koreanConversionMode(conversion, ok != 0)
}

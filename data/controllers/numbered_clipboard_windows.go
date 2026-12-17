package controllers

import (
	"log/slog"
	"time"
	"unsafe"
)

var (
	numberClipboardSequence = imeUser32.NewProc("GetClipboardSequenceNumber")
	numberClipboardOwner    = imeUser32.NewProc("GetClipboardOwner")
)

type numberedClipboardTarget struct {
	window, focus uintptr
	pid           uint32
}

func activeNumberedClipboardTarget() numberedClipboardTarget {
	window, _, _ := imeGetForegroundWindow.Call()
	if window == 0 {
		return numberedClipboardTarget{}
	}
	var pid uint32
	thread, _, _ := imeGetWindowThreadProcessID.Call(window, uintptr(unsafe.Pointer(&pid)))
	if thread == 0 || pid == 0 {
		return numberedClipboardTarget{}
	}
	info := guiThreadInfo{size: uint32(unsafe.Sizeof(guiThreadInfo{}))}
	imeGetGUIThreadInfo.Call(thread, uintptr(unsafe.Pointer(&info)))
	return numberedClipboardTarget{window: window, focus: info.focus, pid: pid}
}

type numberedClipboardSelection struct {
	target       numberedClipboardTarget
	tap          func(string)
	read         func() (string, error)
	copySequence uintptr
}

func newNumberedClipboardSelection(tap func(string), read func() (string, error)) *numberedClipboardSelection {
	return &numberedClipboardSelection{target: activeNumberedClipboardTarget(), tap: tap, read: read}
}

func (s *numberedClipboardSelection) stillFocused() bool {
	return s.target.window != 0 && s.target == activeNumberedClipboardTarget()
}

// copy returns an empty but safe result if Ctrl+C did not publish a new
// selection. In particular, previously copied text is never a trigger.
func (s *numberedClipboardSelection) copy() (string, bool) {
	if !s.stillFocused() {
		return "", false
	}
	before, _, _ := numberClipboardSequence.Call()
	s.tap("c")
	text, seq := s.readNewSelection(before)
	s.copySequence = seq
	return text, s.stillFocused()
}

func (s *numberedClipboardSelection) cut(expected string) bool {
	before, _, _ := numberClipboardSequence.Call()
	if s.copySequence == 0 || before != s.copySequence || !s.stillFocused() {
		return false
	}
	s.tap("x")
	text, seq := s.readNewSelection(before)
	if seq == 0 || text != expected || !s.stillFocused() {
		slog.Warn("Numbered follow-up: cut could not be verified; no further input sent")
		return false
	}
	return true
}

func (s *numberedClipboardSelection) readNewSelection(before uintptr) (string, uintptr) {
	deadline := time.Now().Add(125 * time.Millisecond)
	for time.Now().Before(deadline) && s.stillFocused() {
		owner, _, _ := numberClipboardOwner.Call()
		var ownerPID uint32
		if owner != 0 {
			imeGetWindowThreadProcessID.Call(owner, uintptr(unsafe.Pointer(&ownerPID)))
		}
		if ownerPID == s.target.pid {
			// Read on clipboard ownership from the active app so delayed
			// rendering can complete. Use the text only if the sequence is fresh.
			sequence, _, _ := numberClipboardSequence.Call()
			text, err := s.read()
			after, _, _ := numberClipboardSequence.Call()
			finalOwner, _, _ := numberClipboardOwner.Call()
			if err == nil && text != "" && after != 0 && after != before && owner == finalOwner && sequence == after {
				return text, after
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	return "", 0
}

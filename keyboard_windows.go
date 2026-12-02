package main

import (
	"log"
	"runtime"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	virtualKeySpace      = 0x20
	virtualKeyEscape     = 0x1B
	lowLevelKeyboardHook = 13
	keyDownMessage       = 0x0100
	systemKeyDownMessage = 0x0104
	swallowKeyEvent      = 1
)

var (
	setWindowsHookEx = user32.NewProc("SetWindowsHookExW")
	callNextHookEx   = user32.NewProc("CallNextHookEx")
	getMessage       = user32.NewProc("GetMessageW")
)

type lowLevelKeyboardEvent struct {
	virtualKey uint32
	scanCode   uint32
	flags      uint32
	time       uint32
	extraInfo  uintptr
}

type windowMessage struct {
	window   uintptr
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	cursorX  int32
	cursorY  int32
	reserved uint32
}

type capturedKey struct {
	virtualKey      uint32
	held            bool
	pressCount      atomic.Int64
	consumedPresses int64
}

func newCapturedKey(virtualKey uint32) *capturedKey {
	return &capturedKey{virtualKey: virtualKey}
}

func (key *capturedKey) recordTransition(down bool) {
	if down && !key.held {
		key.pressCount.Add(1)
	}
	key.held = down
}

func (key *capturedKey) justPressed() bool {
	presses := key.pressCount.Load()
	pressed := presses > key.consumedPresses
	key.consumedPresses = presses
	return pressed
}

// The hooked keys are swallowed so they never reach the focused application.
func captureKeys(keys ...*capturedKey) {
	hookInstalled := make(chan struct{})
	go runKeyboardHook(keys, hookInstalled)
	<-hookInstalled
}

func runKeyboardHook(keys []*capturedKey, hookInstalled chan struct{}) {
	runtime.LockOSThread()

	hookProcedure := windows.NewCallback(func(code, message, eventAddress uintptr) uintptr {
		if int32(code) >= 0 {
			event := *(**lowLevelKeyboardEvent)(unsafe.Pointer(&eventAddress))
			for _, key := range keys {
				if event.virtualKey == key.virtualKey {
					key.recordTransition(message == keyDownMessage || message == systemKeyDownMessage)
					return swallowKeyEvent
				}
			}
		}
		nextResult, _, _ := callNextHookEx.Call(0, code, message, eventAddress)
		return nextResult
	})

	var module windows.Handle
	windows.GetModuleHandleEx(0, nil, &module)
	hook, _, err := setWindowsHookEx.Call(lowLevelKeyboardHook, hookProcedure, uintptr(module), 0)
	if hook == 0 {
		log.Fatal(err)
	}
	close(hookInstalled)

	var pendingMessage windowMessage
	for {
		messageStatus, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&pendingMessage)), 0, 0, 0)
		if int32(messageStatus) <= 0 {
			return
		}
	}
}

package main

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	extendedStyleIndex           int32 = -20
	toolWindowStyle                    = 0x00000080
	appWindowStyle                     = 0x00040000
	hideWindowCommand                  = 0
	showWithoutActivationCommand       = 8
	windowLookupInterval               = 50 * time.Millisecond
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	findWindow       = user32.NewProc("FindWindowW")
	getWindowLongPtr = user32.NewProc("GetWindowLongPtrW")
	setWindowLongPtr = user32.NewProc("SetWindowLongPtrW")
	showWindow       = user32.NewProc("ShowWindow")
	isWindowVisible  = user32.NewProc("IsWindowVisible")
)

func isVisible(windowHandle uintptr) bool {
	visible, _, _ := isWindowVisible.Call(windowHandle)
	return visible != 0
}

func findWindowByTitle(windowTitle string) uintptr {
	encodedTitle, _ := windows.UTF16PtrFromString(windowTitle)
	windowHandle, _, _ := findWindow.Call(0, uintptr(unsafe.Pointer(encodedTitle)))
	return windowHandle
}

// Must run outside the Ebitengine update loop: these calls send synchronous messages
// to the window thread, which would deadlock if that thread is waiting on Update.
func hideFromTaskbarWhenCreated(windowTitle string) {
	windowHandle := findWindowByTitle(windowTitle)
	for windowHandle == 0 || !isVisible(windowHandle) {
		time.Sleep(windowLookupInterval)
		windowHandle = findWindowByTitle(windowTitle)
	}

	styleIndex := extendedStyleIndex
	extendedStyle, _, _ := getWindowLongPtr.Call(windowHandle, uintptr(styleIndex))
	extendedStyle = extendedStyle&^appWindowStyle | toolWindowStyle

	showWindow.Call(windowHandle, hideWindowCommand)
	setWindowLongPtr.Call(windowHandle, uintptr(styleIndex), extendedStyle)
	showWindow.Call(windowHandle, showWithoutActivationCommand)
}

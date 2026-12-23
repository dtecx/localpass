// Package autotype types text into another window, like the user would do with
// the keyboard. It works where pasting is blocked, and the text does not go
// through the clipboard.
package autotype

import (
	"errors"
	"fmt"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

var ErrNoWindow = errors.New("there is no other window to type into")

var (
	user32              = windows.NewLazySystemDLL("user32.dll")
	showWindow          = user32.NewProc("ShowWindow")
	getForegroundWindow = user32.NewProc("GetForegroundWindow")
	getClassName        = user32.NewProc("GetClassNameW")
	getAsyncKeyState    = user32.NewProc("GetAsyncKeyState")
	sendInput           = user32.NewProc("SendInput")
)

const (
	minimize = 6 // SW_MINIMIZE

	keyboard  = 1 // INPUT_KEYBOARD
	keyUp     = 2 // KEYEVENTF_KEYUP
	character = 4 // KEYEVENTF_UNICODE

	keyTab = 0x09
)

// modifiers are Shift, Ctrl, Alt and the two Windows keys.
var modifiers = []uintptr{0x10, 0x11, 0x12, 0x5B, 0x5C}

// input is the INPUT structure of Windows in its keyboard variant.
type input struct {
	kind  uint32
	_     uint32
	key   uint16
	char  uint16
	flags uint32
	time  uint32
	extra uintptr
	_     uint64 // the mouse variant is longer
}

// Type minimizes the given window, waits until Windows brings back the one that
// was used before, and types the text there. A tab character is typed as the Tab
// key, which moves the cursor to the next field.
func Type(own uintptr, text string) error {
	showWindow.Call(own, minimize)
	if err := waitFor(func() bool { return isOther(own) && !modifierIsDown() }); err != nil {
		return err
	}
	time.Sleep(150 * time.Millisecond) // the window now puts the cursor back into its text field

	keys := inputs(text)
	if len(keys) == 0 {
		return nil
	}
	sent, _, err := sendInput.Call(uintptr(len(keys)), uintptr(unsafe.Pointer(&keys[0])), unsafe.Sizeof(keys[0]))
	clear(keys)
	if int(sent) != len(keys) {
		return fmt.Errorf("the window does not accept typing: %w", err)
	}
	return nil
}

// waitFor checks the condition for up to two seconds.
func waitFor(condition func() bool) error {
	for range 100 {
		if condition() {
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	return ErrNoWindow
}

// isOther reports whether another window is in use now. The desktop and the
// taskbar do not count: they have nowhere to type.
func isOther(own uintptr) bool {
	window, _, _ := getForegroundWindow.Call()
	if window == 0 || window == own {
		return false
	}
	name := make([]uint16, 64)
	getClassName.Call(window, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
	switch windows.UTF16ToString(name) {
	case "Progman", "WorkerW", "Shell_TrayWnd":
		return false
	}
	return true
}

// modifierIsDown reports whether the user still holds a key that would turn
// letters into shortcuts.
func modifierIsDown() bool {
	for _, key := range modifiers {
		if state, _, _ := getAsyncKeyState.Call(key); state&0x8000 != 0 {
			return true
		}
	}
	return false
}

// inputs returns the presses and releases of keys that type the text.
func inputs(text string) []input {
	var keys []input
	for _, unit := range utf16.Encode([]rune(text)) {
		press := input{kind: keyboard, char: unit, flags: character}
		if unit == '\t' {
			press = input{kind: keyboard, key: keyTab}
		}
		release := press
		release.flags |= keyUp
		keys = append(keys, press, release)
	}
	return keys
}

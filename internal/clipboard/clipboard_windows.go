// Package clipboard puts a secret on the Windows clipboard for a short time.
package clipboard

import (
	"fmt"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                     = windows.NewLazySystemDLL("user32.dll")
	openClipboard              = user32.NewProc("OpenClipboard")
	closeClipboard             = user32.NewProc("CloseClipboard")
	emptyClipboard             = user32.NewProc("EmptyClipboard")
	setClipboardData           = user32.NewProc("SetClipboardData")
	isClipboardFormatAvailable = user32.NewProc("IsClipboardFormatAvailable")
	registerClipboardFormat    = user32.NewProc("RegisterClipboardFormatW")

	kernel32      = windows.NewLazySystemDLL("kernel32.dll")
	globalAlloc   = kernel32.NewProc("GlobalAlloc")
	globalFree    = kernel32.NewProc("GlobalFree")
	globalLock    = kernel32.NewProc("GlobalLock")
	globalUnlock  = kernel32.NewProc("GlobalUnlock")
	rtlMoveMemory = kernel32.NewProc("RtlMoveMemory")
)

const (
	formatUnicodeText = 13 // CF_UNICODETEXT
	memoryMoveable    = 2  // GMEM_MOVEABLE, required by SetClipboardData

	// formatNoHistory tells Windows to keep the content out of the clipboard
	// history (Win+V) and of the clipboard shared between devices.
	formatNoHistory = "ExcludeClipboardContentFromMonitorProcessing"

	// formatOurs marks the content as put there by this program. The mark
	// disappears as soon as anything else is copied.
	formatOurs = "LocalPass secret"
)

// Clipboard copies secrets and removes them later. The zero value is ready to use.
type Clipboard struct {
	mu    sync.Mutex
	timer *time.Timer
}

// Copy puts the secret on the clipboard and removes it after the given time.
func (c *Clipboard) Copy(secret string, ttl time.Duration) error {
	text, err := windows.UTF16FromString(secret)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	err = withClipboard(func() error {
		if ok, _, err := emptyClipboard.Call(); ok == 0 {
			return fmt.Errorf("empty the clipboard: %w", err)
		}
		// The marks go first: if the text were first and a mark failed,
		// the secret would stay on the clipboard without protection.
		for _, name := range []string{formatNoHistory, formatOurs} {
			if err := setData(formatID(name), []uint16{0}); err != nil {
				return err
			}
		}
		return setData(formatUnicodeText, text)
	})
	if err != nil {
		return err
	}
	if c.timer != nil {
		c.timer.Stop()
	}
	c.timer = time.AfterFunc(ttl, func() {
		for c.Clear() != nil { // another program holds the clipboard, so try until it lets go
			time.Sleep(time.Second)
		}
	})
	return nil
}

// Clear removes the secret now, unless something else has been copied since.
func (c *Clipboard) Clear() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	return withClipboard(func() error {
		if ours, _, _ := isClipboardFormatAvailable.Call(formatID(formatOurs)); ours == 0 {
			return nil
		}
		if ok, _, err := emptyClipboard.Call(); ok == 0 {
			return fmt.Errorf("empty the clipboard: %w", err)
		}
		return nil
	})
}

// withClipboard runs f while this program holds the clipboard. Only one program
// can hold it at a time, usually for a moment, so it tries for half a second.
func withClipboard(f func() error) error {
	runtime.LockOSThread() // the clipboard has to be closed by the thread that opened it
	defer runtime.UnlockOSThread()

	for attempt := 1; ; attempt++ {
		ok, _, err := openClipboard.Call(0)
		if ok != 0 {
			break
		}
		if attempt == 50 {
			return fmt.Errorf("the clipboard is used by another program: %w", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	defer closeClipboard.Call()
	return f()
}

// setData hands a copy of the data over to the clipboard.
func setData(format uintptr, data []uint16) error {
	size := uintptr(len(data)) * unsafe.Sizeof(data[0])
	handle, _, err := globalAlloc.Call(memoryMoveable, size)
	if handle == 0 {
		return fmt.Errorf("allocate clipboard memory: %w", err)
	}
	address, _, err := globalLock.Call(handle)
	if address == 0 {
		globalFree.Call(handle)
		return fmt.Errorf("lock clipboard memory: %w", err)
	}
	rtlMoveMemory.Call(address, uintptr(unsafe.Pointer(&data[0])), size)
	globalUnlock.Call(handle)
	if ok, _, err := setClipboardData.Call(format, handle); ok == 0 {
		globalFree.Call(handle) // on success the system owns the memory
		return fmt.Errorf("write to the clipboard: %w", err)
	}
	return nil
}

func formatID(name string) uintptr {
	text, err := windows.UTF16PtrFromString(name)
	if err != nil {
		panic(err) // the names are constants without a zero byte
	}
	id, _, _ := registerClipboardFormat.Call(uintptr(unsafe.Pointer(text)))
	return id
}

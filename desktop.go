package main

import (
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"localpass/internal/autotype"
)

// desktop gives the service access to the window of the program, the dialogs
// of Windows and the web browser.
type desktop struct {
	program *application.App
	window  *application.WebviewWindow
}

func (d *desktop) Locked() { d.program.Event.Emit("locked") }

func (d *desktop) OpenFile(title, pattern string) (string, error) {
	return unlessCancelled(d.program.Dialog.OpenFile().
		SetTitle(title).
		AddFilter(pattern, pattern).
		AttachToWindow(d.window).
		PromptForSingleSelection())
}

func (d *desktop) SaveFile(title, name string) (string, error) {
	pattern := "*" + filepath.Ext(name)
	return unlessCancelled(d.program.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:    title,
		Filename: name,
		Filters:  []application.FileFilter{{DisplayName: pattern, Pattern: pattern}},
		Window:   d.window,
	}).PromptForSingleSelection())
}

// unlessCancelled turns the error that Wails reports when the user closes
// a dialog into an empty path. Wails does not export this error, only its text.
func unlessCancelled(path string, err error) (string, error) {
	if err != nil && err.Error() == "cancelled by user" {
		return "", nil
	}
	return path, err
}

func (d *desktop) OpenURL(address string) error { return d.program.Browser.OpenURL(address) }

func (d *desktop) Type(text string) error {
	return autotype.Type(uintptr(d.window.NativeWindow()), text)
}

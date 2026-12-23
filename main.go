// LocalPass is a password manager that keeps everything in one encrypted file
// on the user's computer.
package main

import (
	"embed"
	"flag"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"golang.org/x/sys/windows"

	"localpass/internal/app"
	"localpass/internal/clipboard"
	"localpass/internal/vault"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	path := flag.String("vault", "", `vault file (default %AppData%\LocalPass\vault.db)`)
	flag.Parse()
	if err := run(*path); err != nil {
		// The program has no console, so this is the only way to show the reason.
		windows.MessageBox(0, windows.StringToUTF16Ptr("LocalPass cannot start: "+err.Error()),
			windows.StringToUTF16Ptr("LocalPass"), windows.MB_ICONERROR)
		os.Exit(1)
	}
}

func run(path string) error {
	if path == "" {
		config, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		path = filepath.Join(config, "LocalPass", "vault.db")
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	v, err := vault.Open(path)
	if err != nil {
		return err
	}

	var program *application.App
	service := app.New(v, &clipboard.Clipboard{}, func() { program.Event.Emit("locked") })
	var window *application.WebviewWindow
	program = application.New(application.Options{
		Name:     "LocalPass",
		Services: []application.Service{application.NewService(service)},
		Assets:   application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Windows: application.WindowsOptions{
			WebviewUserDataPath: filepath.Join(cache, "LocalPass"),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "LocalPass",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				window.Restore()
				window.Focus()
			},
		},
	})
	window = program.Window.NewWithOptions(windowOptions())
	program.Event.OnApplicationEvent(events.Windows.APMSuspend, func(*application.ApplicationEvent) {
		service.Lock() // the computer is going to sleep
	})
	return program.Run()
}

// windowOptions makes the title bar a part of the interface: both are petrol (#0C4A4E).
func windowOptions() application.WebviewWindowOptions {
	bar := &application.WindowTheme{
		TitleBarColour:  application.NewRGBPtr(0x0C, 0x4A, 0x4E),
		TitleTextColour: application.NewRGBPtr(0xF7, 0xF5, 0xEE),
		BorderColour:    application.NewRGBPtr(0x0C, 0x4A, 0x4E),
	}
	return application.WebviewWindowOptions{
		Title:            "LocalPass",
		Width:            1080,
		Height:           720,
		MinWidth:         760,
		MinHeight:        540,
		BackgroundColour: application.NewRGB(0x0C, 0x4A, 0x4E),
		Windows: application.WindowsWindow{
			Theme:       application.Dark, // light window buttons on the dark bar
			CustomTheme: application.ThemeSettings{DarkModeActive: bar, DarkModeInactive: bar},
		},
	}
}

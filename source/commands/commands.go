package commands

import (
	"nixriot/audio"
	"nixriot/battery"
	"nixriot/brightness"
	"nixriot/browser"
	"nixriot/captive"
	"nixriot/config"
	"nixriot/files"
	"nixriot/focusapp"
	"nixriot/keymap"
	"nixriot/locale"
	"nixriot/media"
	"nixriot/nightlight"
	"nixriot/power"
	"nixriot/props"
	"nixriot/record"
	"nixriot/screenshot"
	"nixriot/shell"
	"nixriot/smartclose"
	"nixriot/sysload"
	"nixriot/themes"
	"nixriot/update"
	"nixriot/vault"
	"nixriot/vibrance"
	"nixriot/vpn"
	"nixriot/weather"
)

// RegisterAll populates the registry with all nixriot commands.
func RegisterAll(r *Registry) {
	r.Register(&Command{
		Name:        "sysload",
		Category:    "System",
		Description: "Report CPU, memory, GPU, temperature, and disk load",
		Run:         sysload.Run,
	})
	r.Register(&Command{
		Name:        "weather",
		Category:    "Desktop",
		Description: "Fetch current weather or the 7-day forecast",
		Run:         weather.Run,
	})
	r.Register(&Command{
		Name:        "record",
		Category:    "Desktop",
		Description: "Record the screen, pause, stop, and list microphones",
		Run:         record.Run,
	})
	r.Register(&Command{
		Name:        "audio",
		Category:    "Desktop",
		Description: "List and control per-app audio streams",
		Run:         audio.Run,
	})
	r.Register(&Command{
		Name:        "brightness",
		Category:    "Desktop",
		Description: "Detect and control display brightness",
		Run:         brightness.Run,
	})
	r.Register(&Command{
		Name:        "power",
		Category:    "Desktop",
		Description: "Read and set the power profile",
		Run:         power.Run,
	})
	r.Register(&Command{
		Name:        "nightlight",
		Category:    "Desktop",
		Description: "Control the hyprsunset night light",
		Run:         nightlight.Run,
	})
	r.Register(&Command{
		Name:        "vibrance",
		Category:    "Desktop",
		Description: "Generate and apply the vibrance shader",
		Run:         vibrance.Run,
	})
	r.Register(&Command{
		Name:        "props",
		Category:    "Desktop",
		Description: "Inspect file and directory properties",
		Run:         props.Run,
	})
	r.Register(&Command{
		Name:        "files",
		Category:    "Desktop",
		Description: "Browse, copy, and manage files, apps, and drives",
		Run:         files.Run,
	})
	r.Register(&Command{
		Name:        "captive",
		Category:    "Desktop",
		Description: "Probe for a captive portal and offer sign-in",
		Run:         captive.Run,
	})
	r.Register(&Command{
		Name:        "focus-app",
		Category:    "Desktop",
		Description: "Focus or launch the application behind a notification",
		Run:         focusapp.Run,
	})
	r.Register(&Command{
		Name:        "smart-close",
		Category:    "Desktop",
		Description: "Close an open NixRiot overlay, then the focused window",
		Run:         smartclose.Run,
	})
	r.Register(&Command{
		Name:        "media",
		Category:    "Desktop",
		Description: "Probe, cut, crop, and open media files",
		Run:         media.Run,
	})
	r.Register(&Command{
		Name:        "battery",
		Category:    "Desktop",
		Description: "Report battery details and charge history",
		Run:         battery.Run,
	})
	r.Register(&Command{
		Name:        "themes",
		Category:    "Desktop",
		Description: "Wallpaper themes and thumbnail cache",
		Run:         themes.Run,
	})
	r.Register(&Command{
		Name:        "config",
		Category:    "Configuration",
		Description: "Render compositor configuration from settings",
		Run:         config.Run,
	})
	r.Register(&Command{
		Name:        "locale",
		Category:    "Configuration",
		Description: "Inspect and change the system locale",
		Run:         locale.Run,
	})
	r.Register(&Command{
		Name:        "vpn",
		Category:    "Network",
		Description: "Inspect and control VPN clients and profiles",
		Run:         vpn.Run,
	})
	r.Register(&Command{
		Name:        "screenshot",
		Category:    "Desktop",
		Description: "Capture a region screenshot and crop the frozen frame",
		Run:         screenshot.Run,
	})
	r.Register(&Command{
		Name:        "browser",
		Category:    "Desktop",
		Description: "List browsers and manage the default browser",
		Run:         browser.Run,
	})
	r.Register(&Command{
		Name:        "vault",
		Category:    "Desktop",
		Description: "Load, save, and wipe the encrypted password vault",
		Run:         vault.Run,
	})
	r.Register(&Command{
		Name:        "update",
		Category:    "System",
		Description: "Check for and apply NixRiot updates",
		Run:         update.Run,
	})
	r.Register(&Command{
		Name:        "keymap",
		Category:    "Configuration",
		Description: "Toggle the Hyprland key-capture submap",
		Run:         keymap.Run,
	})
	r.Register(&Command{
		Name:        "shell",
		Category:    "System",
		Description: "Control the desktop shell session and idle actions",
		Run:         shell.Run,
	})
}

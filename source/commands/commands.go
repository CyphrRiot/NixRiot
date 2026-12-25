package commands

import (
	"nixriot/sysload"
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
}

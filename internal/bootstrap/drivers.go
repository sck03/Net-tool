package bootstrap

import (
	"networkworkbench/internal/adapters/commands"
	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/adapters/readonly"
	"networkworkbench/internal/ports"
)

// Drivers constructs the same immutable driver instances for runtime and the
// offline catalog exporter. It opens no database or transport.
func Drivers() map[string]ports.Driver {
	drivers := map[string]ports.Driver{
		"comware5": comware.Driver{Platform: "comware5"},
		"comware7": comware.Driver{Platform: "comware7"},
	}
	for _, family := range commands.Families() {
		if family.ReadOnly {
			drivers[family.ID] = readonly.Driver{Platform: family.ID}
		}
	}
	return drivers
}

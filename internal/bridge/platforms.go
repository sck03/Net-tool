package bridge

import (
	"networkworkbench/internal/adapters/commands"
	"networkworkbench/internal/domain"
)

type Platform struct {
	ID           string              `json:"id"`
	Label        string              `json:"label"`
	Vendor       string              `json:"vendor"`
	Capabilities []domain.Capability `json:"capabilities"`
}

func (a *App) Platforms() []Platform {
	families := commands.Families()
	result := make([]Platform, 0, len(families))
	for _, family := range families {
		result = append(result, Platform{family.ID, family.Label, family.Vendor, a.service.PlatformCapabilities(family.ID)})
	}
	return result
}

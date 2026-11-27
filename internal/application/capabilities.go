package application

import "networkworkbench/internal/domain"

// Implementation support remains available without a live connection. Only
// session capabilities describe permission on the observed device/transport.
func (s *Service) PlatformCapabilities(platform string) []domain.Capability {
	if driver := s.drivers[platform]; driver != nil {
		return driver.Capabilities(domain.Identity{}, "")
	}
	return []domain.Capability{}
}

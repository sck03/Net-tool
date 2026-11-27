package application

import (
	"fmt"
	"networkworkbench/internal/domain"
)

func (s *Service) resolveConnection(d domain.Device, endpointID string, c domain.Credentials) (domain.Endpoint, domain.Credentials, error) {
	for _, e := range d.Endpoints {
		if e.ID != endpointID {
			continue
		}
		if c == (domain.Credentials{}) && e.CredentialRef != "" {
			var err error
			c, err = s.secrets.Get(e.CredentialRef)
			if err != nil {
				return e, c, err
			}
		}
		if e.Kind == "ssh" {
			if err := domain.ValidateCredentials(c); err != nil {
				return e, c, err
			}
		}
		return e, c, nil
	}
	return domain.Endpoint{}, c, fmt.Errorf("端点不存在")
}

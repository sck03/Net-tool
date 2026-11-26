package bootstrap

import (
	"context"
	"testing"

	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

type forbiddenConnector struct{ called bool }

func (c *forbiddenConnector) Open(context.Context, domain.Device, domain.Endpoint, domain.Credentials) (ports.Session, error) {
	c.called = true
	return nil, nil
}
func TestReviewRejectsEvenExistingPhysicalEndpoints(t *testing.T) {
	real := &forbiddenConnector{}
	c := Connector{Real: real, Review: true}
	for _, kind := range []string{"ssh", "serial"} {
		if _, err := c.Open(context.Background(), domain.Device{}, domain.Endpoint{Kind: kind}, domain.Credentials{}); err == nil {
			t.Fatal("review accepted physical endpoint")
		}
		if _, err := c.OpenTerminal(context.Background(), domain.Device{}, domain.Endpoint{Kind: kind}, domain.Credentials{}, 100, 30); err == nil {
			t.Fatal("review accepted physical interactive endpoint")
		}
	}
	if real.called {
		t.Fatal("review reached physical connector")
	}
}

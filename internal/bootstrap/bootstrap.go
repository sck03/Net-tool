// Package bootstrap is the composition root; only it knows all concrete adapters.
package bootstrap

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"networkworkbench/internal/adapters/discovery"
	"networkworkbench/internal/adapters/simulator"
	"networkworkbench/internal/application"
	"networkworkbench/internal/bridge"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/storage"
	"networkworkbench/internal/transport"
	"networkworkbench/internal/vault"
)

type Connector struct {
	Real   ports.Connector
	Sim    ports.Connector
	Review bool
}

func (c Connector) ValidateConnection(e domain.Endpoint, credentials domain.Credentials) error {
	if e.Kind != "sim" {
		if c.Review {
			return fmt.Errorf("浏览器审阅服务只允许模拟设备")
		}
		if validator, ok := c.Real.(ports.ConnectionValidator); ok {
			return validator.ValidateConnection(e, credentials)
		}
	}
	return nil
}

func (c Connector) Forget(id string) {
	if cache, ok := c.Sim.(ports.DeviceForgetter); ok {
		cache.Forget(id)
	}
}

func (c Connector) Open(ctx context.Context, d domain.Device, e domain.Endpoint, cred domain.Credentials) (ports.Session, error) {
	if e.Kind == "sim" {
		return c.Sim.Open(ctx, d, e, cred)
	}
	if c.Review {
		return nil, fmt.Errorf("审阅服务禁止访问真实设备，包括已有档案中的端点")
	}
	return c.Real.Open(ctx, d, e, cred)
}

func (c Connector) OpenTerminal(ctx context.Context, d domain.Device, e domain.Endpoint, cred domain.Credentials, cols, rows int) (ports.InteractiveSession, error) {
	selected := c.Real
	if e.Kind == "sim" {
		selected = c.Sim
	} else if c.Review {
		return nil, fmt.Errorf("审阅服务禁止手工终端访问真实设备")
	}
	connector, ok := selected.(ports.TerminalConnector)
	if !ok {
		return nil, fmt.Errorf("该通道未实现手工终端")
	}
	return connector.OpenTerminal(ctx, d, e, cred, cols, rows)
}

type Runtime struct {
	App     *bridge.App
	Startup func(context.Context)
	Service *application.Service
	Store   *storage.Store
}

func DefaultDirectory() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base, _ = os.UserConfigDir()
	}
	return filepath.Join(base, "NetWorkbench")
}
func Open(dir string, review bool) (*Runtime, error) {
	if dir == "" {
		dir = DefaultDirectory()
	}
	key, err := vault.LoadKey(dir)
	if err != nil {
		return nil, err
	}
	store, err := storage.New(dir, key)
	if err != nil {
		return nil, err
	}
	sim := simulator.New(store)
	connector := Connector{Real: transport.Connector{}, Sim: sim, Review: review}
	service := application.New(store, storage.Secrets{Store: store}, connector, Drivers(), application.WithPlatformDetector(discovery.Detector{}))
	app, start := bridge.New(service, bridge.Options{Directory: dir, Review: review, Fault: sim.Fault})
	return &Runtime{app, start, service, store}, nil
}
func (r *Runtime) Close() { r.Service.Close(); r.Store.Close() }

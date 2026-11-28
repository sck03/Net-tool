package simulator

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"

	"networkworkbench/internal/adapters/commands"
	"networkworkbench/internal/domain"
)

// Synthetic read-only fixtures exercise wiring, never certify firmware behavior.
type readonlySession struct {
	platform string
	closed   atomic.Bool
}

func (s *readonlySession) Close() error {
	s.closed.Store(true)
	return nil
}
func (s *readonlySession) Closed() bool { return s.closed.Load() }
func (s *readonlySession) Execute(ctx context.Context, step domain.Step) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if s.closed.Load() {
		return "", fmt.Errorf("模拟会话已关闭")
	}
	f, _ := commands.Lookup(s.platform)
	allowed := false
	for _, q := range commands.Queries(s.platform) {
		if q == step.Command {
			allowed = true
		}
	}
	if !allowed {
		return "", domain.ErrCommandRejected
	}
	switch step.Command {
	case "display version":
		return "SIM Huawei Versatile Routing Platform Software\nVRP (R) software, Version " + strings.TrimPrefix(s.platform, "vrp") + ".000 (SYNTHETIC)", nil
	case "show version":
		return "SIM Ruijie Networks\nRGOS Software, Version " + strings.TrimPrefix(s.platform, "rgos") + ".0 (SYNTHETIC)", nil
	case "display current-configuration", "display saved-configuration":
		return "#\nsysname LAB-HUAWEI\n#\nreturn", nil
	case "show running-config", "show startup-config":
		return "!\nhostname LAB-RUIJIE\n!\nend", nil
	default:
		return "SIM " + f.Label + ": synthetic query fixture; no physical data", nil
	}
}

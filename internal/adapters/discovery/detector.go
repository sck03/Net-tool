// Package discovery probes the OS family before selecting a resource driver.
package discovery

import (
	"context"
	"errors"
	"fmt"

	"networkworkbench/internal/adapters/commands"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

type Detector struct{}

func (Detector) Detect(ctx context.Context, session ports.Session) (string, error) {
	for _, command := range []string{"display version", "show version"} {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		output, err := session.Execute(ctx, domain.Step{Command: command, Purpose: "识别厂商与系统版本", Effect: "none"})
		if cancelled := ctx.Err(); cancelled != nil {
			return "", cancelled
		}
		if err != nil {
			if errors.Is(err, domain.ErrCommandRejected) {
				continue
			}
			return "", fmt.Errorf("自动识别中断，请检查登录、权限和连接状态: %w", err)
		}
		if platform := commands.IdentifyVersion(output); platform != "" {
			return platform, nil
		}
		return "", fmt.Errorf("版本输出未能唯一识别受支持的系统分支；请核对完整版本，必要时手动选择系统或使用手工终端")
	}
	return "", fmt.Errorf("设备拒绝版本查询；请核对权限，或手动选择系统后重试")
}

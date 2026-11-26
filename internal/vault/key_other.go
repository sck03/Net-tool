//go:build !windows

package vault

import "fmt"

func LoadKey(dir string) ([]byte, error) {
	return nil, fmt.Errorf("桌面数据密钥需要 Windows DPAPI；其他平台仅运行注入测试密钥的测试")
}

package domain

import "strings"

// StructuralEditReason is shared by planning and presentation; capabilities
// still decide which operations a driver implements and can execute.
func (p Interface) StructuralEditReason() string {
	if p.Protected {
		return "这是受保护接口，普通变更已禁用。"
	}
	if len(p.Unknown) > 0 {
		return "此接口含未建模配置，不能改变二三层属性；可修改描述和管理状态。"
	}
	return ""
}

// InterfaceIPv4Constraints describes address limits without device commands.
// Adapters own the values; clients can validate before submitting an intent.
type InterfaceIPv4Constraints struct {
	MaxPrefixLength      int      `json:"maxPrefixLength"`
	HostPrefixInterfaces []string `json:"hostPrefixInterfaces"`
}

func (c InterfaceIPv4Constraints) MaxPrefixFor(name string) int {
	for _, prefix := range c.HostPrefixInterfaces {
		if strings.HasPrefix(name, prefix) {
			return 32
		}
	}
	return c.MaxPrefixLength
}

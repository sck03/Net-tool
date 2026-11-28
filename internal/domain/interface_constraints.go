package domain

import "strings"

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

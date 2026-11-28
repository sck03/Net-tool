package domain

// Shared budgets bound retained resources and VLAN range expansion work.
const (
	MaxConnections   = 16
	MaxVLANID        = 4094
	MaxInterfaces    = 512
	MaxRoutes        = 4096
	MaxSSHUsers      = 4096
	MaxVLANExpansion = 262144
	MaxVLANWork      = 1 << 20
	MaxConfigBytes   = 4 << 20
	MaxConfigLines   = 32768
)

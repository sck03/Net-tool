package domain

// Shared status vocabulary is also the source for generated TypeScript unions.
type JobStatus string

const (
	JobStatusQueued              JobStatus = "queued"
	JobStatusPreflight           JobStatus = "preflight"
	JobStatusNotStarted          JobStatus = "not_started"
	JobStatusStale               JobStatus = "stale"
	JobStatusApplying            JobStatus = "applying"
	JobStatusInterrupted         JobStatus = "interrupted"
	JobStatusVerifying           JobStatus = "verifying"
	JobStatusManagementVerifying JobStatus = "management_verifying"
	JobStatusAppliedUnsaved      JobStatus = "applied_unsaved"
	JobStatusPersisting          JobStatus = "persisting"
	JobStatusPersisted           JobStatus = "persisted"
	JobStatusSaveUncertain       JobStatus = "save_uncertain"
	JobStatusStorageFailed       JobStatus = "storage_failed"
	JobStatusVerificationFailed  JobStatus = "verification_failed"
	JobStatusClearingStartup     JobStatus = "clearing_startup"
	JobStatusStartupCleared      JobStatus = "startup_cleared"
	JobStatusRebooting           JobStatus = "rebooting"
	JobStatusReidentifying       JobStatus = "reidentifying"
	JobStatusAwaitingBootstrap   JobStatus = "awaiting_bootstrap"
	JobStatusRecoveryRequired    JobStatus = "recovery_required"
)

type AppliedState string

const (
	AppliedNotStarted AppliedState = "not_started"
	AppliedUnknown    AppliedState = "unknown"
	AppliedPartial    AppliedState = "partial"
	AppliedConfirmed  AppliedState = "applied"
	AppliedReset      AppliedState = "startup_cleared_and_rebooted"
)

type VerifiedState string

const (
	VerifiedNotChecked       VerifiedState = "not_checked"
	VerifiedConfiguration    VerifiedState = "configuration_passed"
	VerifiedManagement       VerifiedState = "management_passed"
	VerifiedManagementFailed VerifiedState = "management_failed"
	VerifiedFailed           VerifiedState = "failed"
	VerifiedIncomplete       VerifiedState = "incomplete"
	VerifiedDefault          VerifiedState = "default_verified"
)

type PersistedState string

const (
	PersistedNotRequested PersistedState = "not_requested"
	PersistedNotAttempted PersistedState = "not_attempted"
	PersistedUnknown      PersistedState = "unknown"
	PersistedConfirmed    PersistedState = "confirmed"
)

type CapabilityStatus string

const (
	CapabilityStatusImplemented        CapabilityStatus = "implemented"
	CapabilityStatusSimulationVerified CapabilityStatus = "simulation_verified"
	CapabilityStatusExperimental       CapabilityStatus = "experimental"
	CapabilityStatusNotImplemented     CapabilityStatus = "not_implemented"
)

type CapabilityID string

const (
	CapabilityIDFactsRead            CapabilityID = "facts.read"
	CapabilityIDConfigRunningRead    CapabilityID = "config.running.read"
	CapabilityIDConfigStartupRead    CapabilityID = "config.startup.read"
	CapabilityIDSystemName           CapabilityID = "system.name"
	CapabilityIDInterfaceDescription CapabilityID = "interface.description"
	CapabilityIDInterfaceAdminState  CapabilityID = "interface.admin_state"
	CapabilityIDInterfaceIpv4        CapabilityID = "interface.ipv4"
	CapabilityIDVlanEnsure           CapabilityID = "vlan.ensure"
	CapabilityIDVlanDelete           CapabilityID = "vlan.delete"
	CapabilityIDSwitchportAccess     CapabilityID = "switchport.access"
	CapabilityIDSwitchportTrunk      CapabilityID = "switchport.trunk"
	CapabilityIDRouteStaticIpv4      CapabilityID = "route.static.ipv4"
	CapabilityIDBootstrapSsh         CapabilityID = "bootstrap.ssh"
	CapabilityIDConfigApply          CapabilityID = "config.apply"
	CapabilityIDConfigPersist        CapabilityID = "config.persist"
	CapabilityIDResetStartup         CapabilityID = "reset.startup"
	CapabilityIDSystemReboot         CapabilityID = "system.reboot"
)

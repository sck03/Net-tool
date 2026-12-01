package bridge

import (
	"maps"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/session/cli"
	"slices"
	"strings"
)

// Only the original stored plan can be executed. Keep its sealed digest while
// projecting the fields needed for review, without copying intents or secrets.
func redactPlan(p domain.Plan) PlanView {
	view := PlanView{
		ID: p.ID, DeviceID: p.DeviceID, SnapshotID: p.SnapshotID, Identity: p.Identity,
		ProfileVersion: p.ProfileVersion, Kind: p.Kind, Executable: p.Executable,
		BlockReason: cli.Redact(p.BlockReason), Digest: p.Digest,
		Diff: slices.Clone(p.Diff), Steps: make([]PlanStep, len(p.Steps)),
		Warnings: slices.Clone(p.Warnings),
	}
	for i := range view.Diff {
		diff := &view.Diff[i]
		diff.Resource = cli.Redact(diff.Resource)
		diff.Before = cli.Redact(diff.Before)
		diff.After = cli.Redact(diff.After)
	}
	for i, step := range p.Steps {
		view.Steps[i] = PlanStep{
			Command: cli.Redact(step.Command), Purpose: cli.Redact(step.Purpose),
			Replies: make([]PlanReply, len(step.Replies)),
		}
		for k, reply := range step.Replies {
			view.Steps[i].Replies[k].Answer = cli.Redact(reply.Answer)
		}
	}
	for i := range view.Warnings {
		view.Warnings[i] = cli.Redact(view.Warnings[i])
	}
	return view
}

func redactJob(j domain.JobSummary) domain.JobSummary {
	j.Error, j.Recovery = cli.Redact(j.Error), cli.Redact(j.Recovery)
	return j
}

func redactSnapshot(s domain.SnapshotView) SnapshotView {
	view := SnapshotView{
		ID: s.ID, DeviceID: s.DeviceID, Identity: s.Identity, At: s.At,
		Main: s.Main, Backup: s.Backup, Complete: s.Complete,
		Problems: slices.Clone(s.Problems), RestoreScope: s.RestoreScope,
		State: ResourceState{
			Sysname: s.State.Sysname, SSHEnabled: s.State.SSHEnabled,
			Interfaces: make(map[string]InterfaceView, len(s.State.Interfaces)),
			VLANs:      maps.Clone(s.State.VLANs), Routes: slices.Clone(s.State.Routes),
			SSHUsers: slices.Clone(s.State.SSHUsers),
		},
	}
	for key, port := range s.State.Interfaces {
		view.State.Interfaces[key] = InterfaceView{
			Name: port.Name, Description: cli.Redact(port.Description), Enabled: port.Enabled,
			Mode: port.Mode, AccessVLAN: port.AccessVLAN, PVID: port.PVID,
			Allowed: slices.Clone(port.Allowed), IPv4: port.IPv4, Protected: port.Protected,
			UnknownCount: len(port.Unknown),
		}
	}
	for i := range view.Problems {
		view.Problems[i] = strings.TrimSpace(cli.Redact(view.Problems[i]))
	}
	return view
}

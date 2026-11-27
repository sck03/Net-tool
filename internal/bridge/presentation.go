package bridge

import (
	"maps"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/session/cli"
	"slices"
	"strings"
)

// Presentation copies retain the sealed digest. Only the original stored plan
// can be executed; redaction must never reseal or mutate that original.
func redactPlan(p domain.Plan) domain.Plan {
	p.Diff = slices.Clone(p.Diff)
	for i := range p.Diff {
		p.Diff[i].Resource = cli.Redact(p.Diff[i].Resource)
		p.Diff[i].Before = cli.Redact(p.Diff[i].Before)
		p.Diff[i].After = cli.Redact(p.Diff[i].After)
	}
	p.Steps = slices.Clone(p.Steps)
	for i := range p.Steps {
		step := &p.Steps[i]
		step.Command, step.Purpose = cli.Redact(step.Command), cli.Redact(step.Purpose)
		step.Replies = slices.Clone(step.Replies)
		for k := range step.Replies {
			step.Replies[k].Answer = cli.Redact(step.Replies[k].Answer)
		}
	}
	p.Warnings = slices.Clone(p.Warnings)
	for i := range p.Warnings {
		p.Warnings[i] = cli.Redact(p.Warnings[i])
	}
	p.Intent.Interfaces = slices.Clone(p.Intent.Interfaces)
	for i := range p.Intent.Interfaces {
		if text := p.Intent.Interfaces[i].Description; text != nil {
			value := cli.Redact(*text)
			p.Intent.Interfaces[i].Description = &value
		}
	}
	p.BlockReason = cli.Redact(p.BlockReason)
	return p
}

func redactJob(j domain.JobSummary) domain.JobSummary {
	j.Error, j.Recovery = cli.Redact(j.Error), cli.Redact(j.Recovery)
	return j
}

func redactSnapshot(s domain.SnapshotView) domain.SnapshotView {
	clone := s
	clone.State.Interfaces = maps.Clone(s.State.Interfaces)
	clone.State.VLANs = maps.Clone(s.State.VLANs)
	clone.State.Routes = slices.Clone(s.State.Routes)
	clone.State.Unknown = slices.Clone(s.State.Unknown)
	clone.State.SSHUsers = slices.Clone(s.State.SSHUsers)
	clone.Problems = slices.Clone(s.Problems)
	for i, v := range clone.State.Unknown {
		clone.State.Unknown[i] = cli.Redact(v)
	}
	for key, p := range clone.State.Interfaces {
		p.Unknown = slices.Clone(p.Unknown)
		p.Allowed = slices.Clone(p.Allowed)
		p.Description = cli.Redact(p.Description)
		for i, v := range p.Unknown {
			p.Unknown[i] = cli.Redact(v)
		}
		clone.State.Interfaces[key] = p
	}
	for i, v := range clone.Problems {
		clone.Problems[i] = strings.TrimSpace(cli.Redact(v))
	}
	return clone
}

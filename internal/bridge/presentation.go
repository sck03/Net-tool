package bridge

import (
	"networkworkbench/internal/domain"
	"networkworkbench/internal/session/cli"
	"slices"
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

func redactJob(j domain.Job) domain.Job {
	j.Error, j.Recovery = cli.Redact(j.Error), cli.Redact(j.Recovery)
	j.Events = slices.Clone(j.Events)
	for i := range j.Events {
		j.Events[i].Message = cli.Redact(j.Events[i].Message)
	}
	return j
}

func snapshotView(s domain.Snapshot) domain.Snapshot {
	s.Raw, s.StartupRaw, s.Main.Raw, s.Backup.Raw = "", "", "", ""
	return redactSnapshot(s)
}

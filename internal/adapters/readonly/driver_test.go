package readonly

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

type recordingSession struct {
	outputs map[string]string
	calls   []string
	fail    string
	failure error
}

func TestUnparsedConfigurationHasOneStoredCopy(t *testing.T) {
	raw := strings.Repeat(" description long unparsed device configuration\n", 10000) + "return"
	s := &recordingSession{outputs: map[string]string{
		"display version":               "Huawei VRP (R) software, Version 8.180",
		"display current-configuration": raw,
		"display startup":               "startup evidence",
	}}
	snap, err := (Driver{Platform: "vrp8"}).Collect(context.Background(), s, "device")
	if err != nil || snap.Raw != raw || snap.Complete || len(snap.State.Unknown) != 1 {
		t.Fatalf("unparsed evidence changed: %v", err)
	}
	encoded, err := json.Marshal(snap)
	if err != nil || len(encoded) > len(raw)*11/10 {
		t.Fatalf("snapshot duplicates unparsed configuration: raw=%d encoded=%d err=%v", len(raw), len(encoded), err)
	}
}

func (s *recordingSession) Close() error { return nil }
func (s *recordingSession) Execute(_ context.Context, step domain.Step) (string, error) {
	if step.Effect != "none" {
		panic("write attempted")
	}
	s.calls = append(s.calls, step.Command)
	if s.fail == step.Command {
		if s.failure != nil {
			return "", s.failure
		}
		return "", domain.ErrCommandRejected
	}
	v, ok := s.outputs[step.Command]
	if !ok {
		return "", errors.New("unexpected command")
	}
	return v, nil
}

func TestReadOnlyEvidenceAndVersionBoundaries(t *testing.T) {
	for _, tc := range []struct{ platform, version string }{
		{"vrp5", "Huawei Versatile Routing Platform Software\nVRP (R) software, Version 5.170 (AR2200 V200R010C00SPC600)"},
		{"vrp8", "Huawei Versatile Routing Platform Software\nVRP (R) software, Version 8.180 (CE6800 V200R005C10)"},
		{"rgos11", "Ruijie Networks\nSystem software version : 11.4(1)B74P22"},
		{"rgos12", "Ruijie Networks\nRGOS Software, Version 12.6(1)B0101"},
	} {
		t.Run(tc.platform, func(t *testing.T) {
			d := Driver{Platform: tc.platform}
			version, running, startup := "display version", "display current-configuration", "display startup"
			if strings.HasPrefix(tc.platform, "rgos") {
				version, running, startup = "show version", "show running-config", "show startup-config"
			}
			s := &recordingSession{outputs: map[string]string{version: tc.version, running: "unparsed configuration", startup: "startup evidence"}}
			snap, err := d.Collect(context.Background(), s, "device")
			if err != nil || snap.Identity.OS != tc.platform || snap.Complete || snap.Main.Status != "unknown" || len(snap.State.Unknown) == 0 || len(s.calls) != 3 {
				t.Fatalf("%+v %v calls=%v", snap, err, s.calls)
			}
			if snap.StartupRaw != "startup evidence" {
				t.Fatal("missing startup evidence")
			}
			foundStartup := false
			for _, cap := range d.Capabilities(domain.Identity{}, "ssh") {
				if cap.ID == "config.startup.read" && cap.Implemented && cap.Enabled {
					foundStartup = true
				}
			}
			if !foundStartup {
				t.Fatal("implemented startup collection missing from capabilities")
			}
			for _, transport := range []string{"sim", "ssh", "serial"} {
				for _, c := range d.Capabilities(domain.Identity{Serial: "SIM-fake", Software: "SIM fake"}, transport) {
					if c.Enabled && !strings.HasSuffix(string(c.ID), ".read") {
						t.Fatal("write enabled", c)
					}
				}
			}
			if _, ok := any(d).(ports.ChangePlanner); ok {
				t.Fatal("read-only driver exposes configuration planning")
			}
			if _, ok := any(d).(ports.ConfigPersister); ok {
				t.Fatal("read-only driver exposes persistence")
			}
			if _, ok := any(d).(ports.ResetDriver); ok {
				t.Fatal("read-only driver exposes reset")
			}
			s.fail = startup
			partial, err := d.Collect(context.Background(), s, "device")
			if err != nil || partial.Complete || len(partial.Problems) != 2 {
				t.Fatal("startup failure hidden")
			}
			s.failure = context.DeadlineExceeded
			if _, err := d.Collect(context.Background(), s, "device"); !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("broken startup stream was reported as a successful connection", err)
			}
			s.failure = nil
			s.fail = ""
			s.outputs[running] = ""
			if _, err = d.Collect(context.Background(), s, "device"); err == nil {
				t.Fatal("empty running accepted")
			}
			for _, invalid := range []string{"unknown", "H3C Comware Software, Version 7.1", strings.ReplaceAll(tc.version, "Huawei", "Other"), strings.ReplaceAll(tc.version, "Ruijie", "Other")} {
				if invalid == tc.version {
					continue
				}
				s.outputs[version] = invalid
				s.calls = nil
				if _, err = d.Collect(context.Background(), s, "device"); err == nil || len(s.calls) != 1 {
					t.Fatal("unrecognized version did not stop collection")
				}
			}
		})
	}
}

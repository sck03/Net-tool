package comware

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

type collectionReplay struct {
	fileReads int
	fileError error
	responses map[string]string
}

func TestPersistIgnoresRouteOrderButDetectsContentChanges(t *testing.T) {
	a := "ip route-static 10.0.0.0 24 192.0.2.1\n"
	b := "ip route-static 10.0.1.0 24 192.0.2.1\n"
	driver := Driver{Platform: "comware5"}
	before, err := driver.Collect(context.Background(), &collectionReplay{responses: map[string]string{"display current-configuration": a + b + "return"}}, "device")
	if err != nil {
		t.Fatal(err)
	}
	beforeHash := domain.Hash(before.State)
	for _, changed := range []bool{false, true} {
		startup := b + a + "return"
		if changed {
			startup = strings.Replace(startup, "10.0.1.0", "10.0.2.0", 1)
		}
		_, err := driver.Persist(context.Background(), &collectionReplay{responses: map[string]string{"save force": "Configuration saved successfully", "display current-configuration": a + b + "return", "more flash:/startup.cfg": startup}}, before)
		if (err != nil) != changed {
			t.Fatalf("changed=%v error=%v", changed, err)
		}
	}
	if domain.Hash(before.State) != beforeHash {
		t.Fatal("fingerprint mutated baseline")
	}
}

func BenchmarkCollectTrunkConfiguration(b *testing.B) {
	var raw strings.Builder
	for i := 1; i <= 48; i++ {
		fmt.Fprintf(&raw, "interface GigabitEthernet1/0/%d\n port link-type trunk\n port trunk permit vlan all\n#\n", i)
	}
	raw.WriteString("return")
	s := &collectionReplay{responses: map[string]string{
		"display current-configuration": raw.String(),
		"more flash:/startup.cfg":       raw.String(),
	}}
	b.ReportAllocs()
	for b.Loop() {
		snapshot, err := (Driver{Platform: "comware5"}).Collect(context.Background(), s, "device")
		if err != nil || !snapshot.Complete {
			b.Fatal(err, snapshot.Problems)
		}
	}
}

func (*collectionReplay) Close() error { return nil }
func (s *collectionReplay) Execute(_ context.Context, step domain.Step) (string, error) {
	if output, ok := s.responses[step.Command]; ok {
		return output, nil
	}
	const config = "sysname LAB\n#\nreturn"
	switch step.Command {
	case "display version":
		return "H3C Comware Software, Version 5.20, Release 2220\nS5120-28C-EI", nil
	case "display device manuinfo":
		return "DEVICE_SERIAL_NUMBER: TEST-ONLY", nil
	case "display irf":
		return "Mode: standalone", nil
	case "display current-configuration":
		return config, nil
	case "display startup":
		return "Next main startup saved-configuration file: flash:/startup.cfg\nNext backup startup saved-configuration file: flash:/startup.cfg", nil
	case "more flash:/startup.cfg":
		s.fileReads++
		return config, s.fileError
	default:
		return "", domain.ErrCommandRejected
	}
}

func TestPersistRequiresPositiveReplyAndStableIdentityAndRunningState(t *testing.T) {
	driver := Driver{Platform: "comware5"}
	before, err := driver.Collect(context.Background(), &collectionReplay{}, "device")
	if err != nil || !before.Complete {
		t.Fatal(err, before.Problems)
	}
	for _, tc := range []struct {
		name, command, output string
		wantError             bool
	}{
		{"normal", "save force", "Configuration saved successfully", false},
		{"unsuccessful", "save force", "Save unsuccessful", true},
		{"negated success", "save force", "Configuration not saved successfully", true},
		{"identity changed", "display device manuinfo", "DEVICE_SERIAL_NUMBER: ANOTHER-DEVICE", true},
		{"running drift", "display current-configuration", "sysname CHANGED\n#\nreturn", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &collectionReplay{responses: map[string]string{"save force": "Configuration saved successfully"}}
			s.responses[tc.command] = tc.output
			saved, err := driver.Persist(context.Background(), s, before)
			if (err != nil) != tc.wantError {
				t.Fatalf("Persist error=%v, wantError=%v", err, tc.wantError)
			}
			if !tc.wantError && (saved.ID == before.ID || !saved.Complete || saved.Main.Status != "complete") {
				t.Fatalf("missing post-save evidence: %+v", saved)
			}
		})
	}
}

func TestSharedStartupFileReadOnceAndTransportFailurePropagates(t *testing.T) {
	driver := Driver{Platform: "comware5"}
	s := &collectionReplay{}
	snap, err := driver.Collect(context.Background(), s, "device")
	if err != nil || !snap.Complete || s.fileReads != 1 || snap.Main != snap.Backup {
		t.Fatalf("shared startup file: %+v reads=%d error=%v", snap, s.fileReads, err)
	}
	s = &collectionReplay{fileError: context.DeadlineExceeded}
	if _, err := driver.Collect(context.Background(), s, "device"); !errors.Is(err, context.DeadlineExceeded) || s.fileReads != 1 {
		t.Fatal("broken stream was hidden or queried again", s.fileReads, err)
	}
	s = &collectionReplay{fileError: domain.ErrCommandRejected}
	snap, err = driver.Collect(context.Background(), s, "device")
	if err != nil || snap.Complete || s.fileReads != 1 || snap.Main.Status != "error" || snap.Backup != snap.Main {
		t.Fatalf("rejected shared file retried or marked complete: %+v reads=%d error=%v", snap, s.fileReads, err)
	}
}

func TestStartupCompletenessPreservesOriginalWithoutDiscardedResources(t *testing.T) {
	for _, raw := range []string{"", "sysname return", "sysname LAB\nreturn extra", "return\n#", "sysname LAB\r\nreturn \r\n\t", "vlan invalid\n#\nreturn"} {
		s := &collectionReplay{responses: map[string]string{"more flash:/startup.cfg": raw}}
		snap, err := (Driver{Platform: "comware5"}).Collect(context.Background(), s, "device")
		if err != nil {
			t.Fatal(err)
		}
		_, parseErr := ParseConfig(raw)
		if snap.Main.Raw != raw || (snap.Main.Status == "complete") != (parseErr == nil) || snap.Main != snap.Backup {
			t.Fatalf("startup framing disagrees with parser for %q: %+v", raw, snap.Main)
		}
	}
}

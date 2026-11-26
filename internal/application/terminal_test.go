package application_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"networkworkbench/internal/domain"
)

func TestManualTerminalOwnsDeviceAndInvalidatesPlans(t *testing.T) {
	f := setup(t, "comware5")
	p := plan(t, f, domain.Intent{Sysname: ptr("OLD")})
	info, err := f.s.OpenTerminal(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{}, 100, 30)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.Collect(context.Background(), f.d.ID); err == nil {
		t.Fatal("automatic read entered manual lease")
	}
	if _, err := f.s.RunQuery(context.Background(), f.d.ID, "display version"); err == nil {
		t.Fatal("query entered manual lease")
	}
	if _, err := f.s.Execute(p.ID, p.Digest, domain.ID(), false); err == nil {
		t.Fatal("old plan entered manual lease")
	}
	if err := f.s.DeleteDevice(f.d.ID); err == nil {
		t.Fatal("deleted device with open manual lease")
	}
	sessions, err := f.s.Sessions()
	if err != nil || sessions[0].ManualID != info.ID || sessions[0].Connected {
		t.Fatalf("%+v %v", sessions, err)
	}
	if err := f.s.WriteTerminal(context.Background(), info.ID, 1, []byte("system-view\rsysname MANUAL-DEVICE\rreturn\r")); err != nil {
		t.Fatal(err)
	}
	var cursor uint64
	var output strings.Builder
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		out, err := f.s.ReadTerminal(info.ID, cursor)
		if err != nil {
			t.Fatal(err)
		}
		cursor = out.Cursor
		output.Write(out.Data)
		if strings.Contains(output.String(), "<MANUAL-DEVICE>") {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if !strings.Contains(output.String(), "<MANUAL-DEVICE>") {
		t.Fatal("manual bytes did not reach simulator", output.String())
	}
	if err := f.s.CloseTerminal(info.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.ReadTerminal(info.ID, 0); err == nil {
		t.Fatal("expired ID reused")
	}
	if _, err := f.s.Execute(p.ID, p.Digest, domain.ID(), false); err == nil {
		t.Fatal("old plan survived manual session")
	}
	snap, err := f.s.Connect(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{})
	if err != nil || snap.State.Sysname != "MANUAL-DEVICE" {
		t.Fatal("manual change not observed", err, snap.State.Sysname)
	}
}

func TestShutdownClosesManualLease(t *testing.T) {
	f := setup(t, "comware7")
	info, err := f.s.OpenTerminal(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{}, 100, 30)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { f.s.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown waited on unreleased manual gate")
	}
	if _, err := f.s.ReadTerminal(info.ID, 0); err == nil {
		t.Fatal("shutdown left manual connection")
	}
	f.s.Close()
}

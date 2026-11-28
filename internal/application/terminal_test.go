package application_test

import (
	"context"
	"net"
	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/application"
	"networkworkbench/internal/ports"
	rawterminal "networkworkbench/internal/session/terminal"
	"networkworkbench/internal/storage"
	"strings"
	"testing"
	"time"

	"networkworkbench/internal/domain"
)

func TestManualTerminalOwnsDeviceAndInvalidatesPlans(t *testing.T) {
	f := setup(t, "comware5")
	p := plan(t, f, domain.Intent{Sysname: ptr("OLD")})
	info, err := f.s.OpenTerminal(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{}, 100, 30, nil)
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
	attachment, err := f.s.AttachTerminal(info.ID, domain.ID(), false)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.s.WriteTerminal(context.Background(), info.ID, attachment.Epoch, 1, []byte("system-view\rsysname MANUAL-DEVICE\rreturn\r")); err != nil {
		t.Fatal(err)
	}
	var cursor uint64
	var output strings.Builder
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		out, err := f.s.ReadTerminal(info.ID, attachment.Epoch, cursor)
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
	if _, err := f.s.ReadTerminal(info.ID, 1, 0); err == nil {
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
	info, err := f.s.OpenTerminal(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{}, 100, 30, nil)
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
	if _, err := f.s.ReadTerminal(info.ID, 1, 0); err == nil {
		t.Fatal("shutdown left manual connection")
	}
	f.s.Close()
}

func TestTerminalReattachmentFencesOldClientAndResumesPosition(t *testing.T) {
	f := setup(t, "comware5")
	ctx := context.Background()
	info, err := f.s.OpenTerminal(ctx, f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{}, 100, 30, nil)
	if err != nil {
		t.Fatal(err)
	}
	first, err := f.s.AttachTerminal(info.ID, domain.ID(), false)
	if err != nil {
		t.Fatal(err)
	}
	var cursor uint64
	deadline := time.Now().Add(2 * time.Second)
	for cursor == 0 && time.Now().Before(deadline) {
		out, err := f.s.ReadTerminal(info.ID, first.Epoch, cursor)
		if err != nil {
			t.Fatal(err)
		}
		cursor = out.Cursor
		time.Sleep(time.Millisecond)
	}
	if cursor == 0 {
		t.Fatal("no banner")
	}
	if _, err := f.s.ReadTerminal(info.ID, first.Epoch, cursor); err != nil {
		t.Fatal(err)
	}
	if err := f.s.WriteTerminal(ctx, info.ID, first.Epoch, 1, []byte("display version\r")); err != nil {
		t.Fatal(err)
	}
	second, err := f.s.AttachTerminal(info.ID, domain.ID(), false)
	if err != nil || second.Epoch <= first.Epoch || second.Cursor != cursor || second.Sequence != 1 {
		t.Fatalf("bad reattachment: %+v %v", second, err)
	}
	if _, err := f.s.ReadTerminal(info.ID, first.Epoch, cursor); err == nil {
		t.Fatal("old reader accepted")
	}
	if err := f.s.WriteTerminal(ctx, info.ID, first.Epoch, 2, []byte("sysname STALE\r")); err == nil {
		t.Fatal("old writer accepted")
	}
	if err := f.s.CloseAttachedTerminal(info.ID, first.Epoch); err == nil {
		t.Fatal("old close accepted")
	}
	if err := f.s.ResizeTerminal(ctx, info.ID, first.Epoch, 80, 24); err == nil {
		t.Fatal("old resize accepted")
	}
	if err := f.s.WriteTerminal(ctx, info.ID, second.Epoch, second.Sequence+1, []byte("system-view\rsysname RESUMED\rreturn\r")); err != nil {
		t.Fatal(err)
	}
	cursor = second.Cursor
	var transcript strings.Builder
	deadline = time.Now().Add(2 * time.Second)
	for !strings.Contains(transcript.String(), "<RESUMED>") && time.Now().Before(deadline) {
		out, err := f.s.ReadTerminal(info.ID, second.Epoch, cursor)
		if err != nil {
			t.Fatal(err)
		}
		cursor = out.Cursor
		transcript.Write(out.Data)
		time.Sleep(time.Millisecond)
	}
	if !strings.Contains(transcript.String(), "<RESUMED>") {
		t.Fatal("resume output missing")
	}
	f.s.CloseTerminal(info.ID)
	snap, err := f.s.Connect(ctx, f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{})
	if err != nil || snap.State.Sysname != "RESUMED" {
		t.Fatalf("resume lost input: %s %v", snap.State.Sysname, err)
	}
}

type endedTerminalConnector struct {
	ports.Connector
	terminal ports.InteractiveSession
}

func (c endedTerminalConnector) OpenTerminal(context.Context, domain.Device, domain.Endpoint, domain.Credentials, int, int) (ports.InteractiveSession, error) {
	return c.terminal, nil
}
func TestRemoteTerminalClosureReleasesDeviceLease(t *testing.T) {
	f := setup(t, "comware5")
	f.s.Close()
	client, server := net.Pipe()
	raw := rawterminal.New(client, nil)
	s := application.New(f.db, storage.Secrets{Store: f.db}, endedTerminalConnector{f.sim, raw}, map[string]ports.Driver{"comware5": comware.Driver{Platform: "comware5"}})
	defer s.Close()
	info, err := s.OpenTerminal(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{}, 100, 30, nil)
	if err != nil {
		t.Fatal(err)
	}
	server.Close()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if err := s.Disconnect(f.d.ID); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("closed terminal retained device gate")
		}
		time.Sleep(time.Millisecond)
	}
	sessions, err := s.Sessions()
	if err != nil || len(sessions) != 1 || sessions[0].ManualID != info.ID || !sessions[0].ManualClosed {
		t.Fatalf("closed transcript masquerades as active: %+v %v", sessions, err)
	}
}

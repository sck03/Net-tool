package bridge

import (
	"context"
	"errors"
	"networkworkbench/internal/transport"
	"testing"
)

type fakeNativeHost struct{ calls int }

func (h *fakeNativeHost) Probe(context.Context, string, int, bool) (string, error) {
	h.calls++
	return "fixture-fingerprint", nil
}
func (h *fakeNativeHost) Ports() ([]transport.SerialPort, error) { h.calls++; return nil, nil }
func (h *fakeNativeHost) SaveBackupPath(context.Context) (string, error) {
	h.calls++
	return "", errors.New("fixture-dialog")
}
func (h *fakeNativeHost) OpenBackupPath(context.Context) (string, error) {
	h.calls++
	return "", errors.New("fixture-dialog")
}
func TestNativeHostBoundaryAndReviewIsolation(t *testing.T) {
	host := &fakeNativeHost{}
	app, _ := New(nil, Options{Host: host})
	if got, err := app.ProbeWithOptions("fixture", 22, false); err != nil || got != "fixture-fingerprint" {
		t.Fatal(got, err)
	}
	if _, err := app.ExportBackup("fixture"); err == nil || err.Error() != "fixture-dialog" {
		t.Fatal("dialog dependency was bypassed", err)
	}
	before := host.calls
	app.options.Review = true
	if _, err := app.ProbeWithOptions("fixture", 22, false); err == nil {
		t.Fatal("review accessed network")
	}
	if _, err := app.ExportBackup("fixture"); err == nil {
		t.Fatal("review opened export")
	}
	if _, err := app.ImportBackup("fixture"); err == nil {
		t.Fatal("review opened import")
	}
	if _, err := app.SerialPorts(); err != nil {
		t.Fatal(err)
	}
	if host.calls != before {
		t.Fatal("review reached native host")
	}
}

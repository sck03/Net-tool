package application_test

import (
	"context"
	"networkworkbench/internal/domain"
	"testing"
)

func TestTerminalAttachmentRecoveryNeverTakesOverNewClient(t *testing.T) {
	for _, responseLost := range []bool{false, true} {
		f := setup(t, "comware5")
		info, err := f.s.OpenTerminal(context.Background(), f.d.ID, f.d.Endpoints[0].ID, domain.Credentials{}, 100, 30, nil)
		if err != nil {
			t.Fatal(err)
		}
		clientID := domain.ID()
		var first domain.TerminalAttachment
		if responseLost {
			first, err = f.s.AttachTerminal(info.ID, clientID, false)
			if err != nil {
				t.Fatal(err)
			}
		}
		recovered, err := f.s.AttachTerminal(info.ID, clientID, true)
		if err != nil || recovered.Epoch == 0 || responseLost && first != recovered {
			t.Fatalf("lost request/reply not recovered: %+v %v", recovered, err)
		}
		newer, err := f.s.AttachTerminal(info.ID, domain.ID(), false)
		if err != nil || newer.Epoch <= recovered.Epoch {
			t.Fatalf("new attachment: %+v %v", newer, err)
		}
		if _, err = f.s.AttachTerminal(info.ID, clientID, true); err == nil {
			t.Fatal("recovery stole newer attachment")
		}
		if err = f.s.CloseAttachedTerminal(info.ID, recovered.Epoch); err == nil {
			t.Fatal("stale close succeeded")
		}
		if err = f.s.CloseAttachedTerminal(info.ID, newer.Epoch); err != nil {
			t.Fatal(err)
		}
		if _, err = f.s.Collect(context.Background(), f.d.ID); err == nil {
			t.Fatal("manual closure restored an automatic baseline")
		}
	}
}

package simulator

import (
	"context"
	"slices"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
	"networkworkbench/internal/storage"
)

func TestStartupAuthenticationFollowsSaveAndReboot(t *testing.T) {
	for _, platform := range []string{"comware5", "comware7"} {
		t.Run(platform, func(t *testing.T) {
			db, err := storage.New(t.TempDir(), []byte(strings.Repeat("k", 32)))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			c := New(db)
			d := domain.Device{ID: domain.ID(), Platform: platform}
			ep := domain.Endpoint{Kind: "sim"}
			console, err := c.Open(context.Background(), d, ep, domain.Credentials{})
			if err != nil {
				t.Fatal(err)
			}
			defer console.Close()
			command := func(cmd string, replies ...domain.Reply) {
				t.Helper()
				if _, err := console.Execute(context.Background(), domain.Step{Command: cmd, Replies: replies}); err != nil {
					t.Fatal(cmd, err)
				}
			}
			authenticate := func(user, password string, want bool) {
				t.Helper()
				session, err := c.Open(context.Background(), d, ep, domain.Credentials{Username: user, Password: password})
				if session != nil {
					session.Close()
				}
				if (err == nil) != want {
					t.Fatalf("authenticate %s: %v, want success=%v", user, err, want)
				}
			}
			command("system-view")
			command("ssh server enable")
			command("local-user operator")
			command("password simple original")
			command("local-user observer")
			command("password simple observer-secret")
			command("save force")
			command("local-user operator")
			command("password simple unsaved")
			command("local-user temporary")
			command("password simple temporary-secret")
			authenticate("operator", "unsaved", true)
			authenticate("observer", "observer-secret", true)
			// Reopening the connector also exercises the encrypted persisted structure.
			if err := console.Close(); err != nil {
				t.Fatal(err)
			}
			console, err = c.Open(context.Background(), d, ep, domain.Credentials{})
			if err != nil {
				t.Fatal(err)
			}
			defer console.Close()
			command("reboot", domain.Reply{Answer: "n"}, domain.Reply{Answer: "y"})
			authenticate("operator", "original", true)
			authenticate("operator", "unsaved", false)
			authenticate("observer", "observer-secret", true)
			authenticate("temporary", "temporary-secret", false)
			var m Machine
			if err := db.Get("sim", d.ID, &m); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(m.State.SSHUsers, []string{"observer", "operator"}) {
				t.Fatalf("users duplicated or not restored: %v", m.State.SSHUsers)
			}
			text, err := console.Execute(context.Background(), domain.Step{Command: "display saved-configuration"})
			if err != nil || strings.Contains(text, "original") || strings.Contains(text, "observer-secret") {
				t.Fatal("credentials exposed in CLI output", err)
			}
			command("local-user operator")
			command("password simple saved-change")
			command("save force")
			command("reboot", domain.Reply{Answer: "n"}, domain.Reply{Answer: "y"})
			authenticate("operator", "saved-change", true)
			authenticate("operator", "original", false)
			command("reset saved-configuration main", domain.Reply{Answer: "y"})
			command("reset saved-configuration backup", domain.Reply{Answer: "y"})
			command("reboot", domain.Reply{Answer: "n"}, domain.Reply{Answer: "y"})
			authenticate("operator", "saved-change", false)
			authenticate("observer", "observer-secret", false)
		})
	}
}

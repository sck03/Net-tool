package cli

import (
	"bufio"
	"context"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"networkworkbench/internal/domain"
)

func wire(t *testing.T, serve func(net.Conn)) *Session {
	t.Helper()
	a, b := net.Pipe()
	s := New(a)
	s.host = "H3C"
	s.timeout = time.Second
	go func() { defer b.Close(); serve(b) }()
	t.Cleanup(func() { s.Close() })
	return s
}
func command(c net.Conn) string {
	r := bufio.NewReader(c)
	v, _ := r.ReadString('\n')
	return strings.TrimSpace(v)
}
func TestArbitraryFragmentationAndEmbeddedPrompt(t *testing.T) {
	s := wire(t, func(c net.Conn) {
		command(c)
		for _, b := range []byte("display version\r\nmessage <Fake> inside output\r\nH3C Comware\r\n<H3C>") {
			c.Write([]byte{b})
		}
		time.Sleep(30 * time.Millisecond)
	})
	out, err := s.Execute(context.Background(), domain.Step{Command: "display version"})
	if err != nil || !strings.Contains(out, "H3C Comware") || strings.Contains(out, "display version") {
		t.Fatalf("%q %v", out, err)
	}
}
func TestPagingAndExplicitConfirmations(t *testing.T) {
	s := wire(t, func(c net.Conn) {
		command(c)
		io.WriteString(c, "display current-configuration\r\nsysname H3C\r\n---- More ----")
		b := make([]byte, 1)
		io.ReadFull(c, b)
		if b[0] != ' ' {
			return
		}
		io.WriteString(c, "\r\n#\r\nreturn\r\n<H3C>")
		time.Sleep(20 * time.Millisecond)
	})
	out, err := s.Execute(context.Background(), domain.Step{Command: "display current-configuration"})
	if err != nil || !strings.Contains(out, "return") {
		t.Fatalf("%q %v", out, err)
	}
}
func TestUnknownQuestionNeverAnswered(t *testing.T) {
	answered := make(chan bool, 1)
	s := wire(t, func(c net.Conn) {
		command(c)
		io.WriteString(c, "Erase all disks? [Y/N]")
		c.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		b := make([]byte, 4)
		n, _ := c.Read(b)
		answered <- n > 0
	})
	if _, err := s.Execute(context.Background(), domain.Step{Command: "query"}); err == nil {
		t.Fatal("unknown confirmation accepted")
	}
	if <-answered {
		t.Fatal("responded to unknown question")
	}
}
func TestRebootDoesNotSaveOldRunning(t *testing.T) {
	answers := make(chan string, 2)
	s := wire(t, func(c net.Conn) {
		command(c)
		io.WriteString(c, "Save the current configuration? [Y/N]")
		answers <- command(c)
		io.WriteString(c, "\r\nReboot the device? [Y/N]")
		answers <- command(c)
		io.WriteString(c, "\r\n<H3C>")
		command(c)
		io.WriteString(c, "display version\r\nComware\r\n<H3C>")
		time.Sleep(20 * time.Millisecond)
	})
	s.host = "EDGE-BEFORE-RESET"
	_, err := s.Execute(context.Background(), domain.Step{Command: "reboot", RestartPrompt: "H3C", Replies: []domain.Reply{{Pattern: `(?i)save the current configuration.*\[Y/N\]`, Answer: "n"}, {Pattern: `(?i)reboot the device.*\[Y/N\]`, Answer: "y"}}})
	if err != nil {
		t.Fatal(err)
	}
	if <-answers != "n" || <-answers != "y" {
		t.Fatal("incorrect confirmation answers")
	}
	if _, err := s.Execute(context.Background(), domain.Step{Command: "display version"}); err != nil || s.host != "H3C" {
		t.Fatalf("restart did not bind new host: %v", err)
	}
}

func TestRestartPromptRequiresExplicitConfirmationAndExactHost(t *testing.T) {
	for _, tc := range []struct {
		name, output     string
		restart, confirm bool
	}{
		{"ordinary command", "<H3C>", false, false},
		{"missing confirmation", "<H3C>", true, false},
		{"wrong hostname", "<Unexpected>", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := wire(t, func(c net.Conn) {
				command(c)
				if tc.confirm {
					io.WriteString(c, "Reboot? [Y/N]")
					command(c)
				}
				io.WriteString(c, "\r\n"+tc.output)
				io.Copy(io.Discard, c)
			})
			s.host = "EDGE"
			step := domain.Step{Command: "display version"}
			if tc.restart {
				step = domain.Step{Command: "reboot", RestartPrompt: "H3C", Replies: []domain.Reply{{Pattern: `Reboot\? \[Y/N\]`, Answer: "y"}}}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
			defer cancel()
			if _, err := s.Execute(ctx, step); err == nil {
				t.Fatal("unconfirmed/unexpected prompt accepted")
			}
		})
	}
}
func TestTimeoutCancelsBlockedIO(t *testing.T) {
	s := wire(t, func(c net.Conn) { command(c); time.Sleep(300 * time.Millisecond) })
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := s.Execute(ctx, domain.Step{Command: "display version"}); err == nil {
		t.Fatal("timeout ignored")
	}
	if time.Since(start) > 250*time.Millisecond {
		t.Fatal("cancellation failed to interrupt stream")
	}
	if _, err := s.Execute(context.Background(), domain.Step{Command: "again"}); err == nil {
		t.Fatal("poisoned session reused")
	}
}
func TestCommandErrorsAndRenamePrompt(t *testing.T) {
	s := wire(t, func(c net.Conn) {
		command(c)
		io.WriteString(c, "sysname NEW\r\n[NEW]")
		time.Sleep(20 * time.Millisecond)
	})
	if _, err := s.Execute(context.Background(), domain.Step{Command: "sysname NEW"}); err != nil {
		t.Fatal(err)
	}
	s = wire(t, func(c net.Conn) {
		command(c)
		io.WriteString(c, "% Unrecognized command found at '^' position.\r\n<H3C>")
		time.Sleep(20 * time.Millisecond)
	})
	if _, err := s.Execute(context.Background(), domain.Step{Command: "bad"}); err == nil {
		t.Fatal("device rejection ignored")
	}
}
func TestNormalizeAndRedact(t *testing.T) {
	v := Normalize("\x1b[31mhello\x1b[0m\r\nabc\bD")
	if v != "hello\nabD" {
		t.Fatal(v)
	}
	out := Redact("sysname H3C\n password cipher 123456\nsnmp-agent community read SECRET\nreturn")
	if strings.Contains(out, "123456") || strings.Contains(out, "SECRET") {
		t.Fatal("secret leaked")
	}
}

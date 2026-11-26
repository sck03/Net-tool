package cli

import (
	"context"
	"io"
	"net"
	"networkworkbench/internal/domain"
	"strings"
	"testing"
	"time"
)

func TestVendorPromptsPagingAndRejections(t *testing.T) {
	for _, tc := range []struct{ name, prompt, query, pager, end string }{
		{"vrp8", "[~H3C]", "display current-configuration", "---- More ----", "return"},
		{"rgos", "H3C#", "show running-config", "--More--", "end"},
		{"rgos_config", "H3C(config)#", "show startup-config", "--More--", "end"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := wire(t, func(c net.Conn) {
				command(c)
				io.WriteString(c, tc.query+"\r\nfirst\r\n"+tc.pager)
				b := make([]byte, 1)
				io.ReadFull(c, b)
				if b[0] != ' ' {
					return
				}
				// An embedded prompt must not terminate a configuration before its terminator.
				io.WriteString(c, "\r\n"+tc.prompt)
				io.WriteString(c, "\r\nlast\r\n"+tc.end+"\r\n"+tc.prompt)
				time.Sleep(20 * time.Millisecond)
			})
			out, err := s.Execute(context.Background(), domain.Step{Command: tc.query})
			if err != nil || !strings.Contains(out, "last") || strings.Contains(out, tc.pager) {
				t.Fatalf("%q %v", out, err)
			}
		})
	}
	for _, message := range []string{"% Invalid input detected at '^' marker.", "% Unknown command", "% Ambiguous command"} {
		s := wire(t, func(c net.Conn) { command(c); io.WriteString(c, message+"\r\nH3C#"); time.Sleep(20 * time.Millisecond) })
		if _, err := s.Execute(context.Background(), domain.Step{Command: "show vlan"}); err == nil {
			t.Fatal("rejection ignored")
		}
	}
}

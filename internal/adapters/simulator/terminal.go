package simulator

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"networkworkbench/internal/adapters/commands"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/session/terminal"
)

type simulatedStream struct {
	net.Conn
	server net.Conn
	done   chan struct{}
	once   sync.Once
}

func (s *simulatedStream) Close() error {
	s.once.Do(func() { s.Conn.Close(); s.server.Close(); <-s.done })
	return nil
}

func (c *Connector) OpenTerminal(ctx context.Context, d domain.Device, e domain.Endpoint, cred domain.Credentials, cols, rows int) (ports.InteractiveSession, error) {
	if !domain.ValidTerminalSize(cols, rows) {
		return nil, fmt.Errorf("终端尺寸超出范围")
	}
	s, err := c.Open(ctx, d, e, cred)
	if err != nil {
		return nil, err
	}
	client, server := net.Pipe() // In-memory stream, no network listener.
	stream := &simulatedStream{Conn: client, server: server, done: make(chan struct{})}
	go func() {
		defer close(stream.done)
		defer server.Close()
		defer s.Close()
		emulateTerminal(server, s, d.Platform)
	}()
	return terminal.New(stream, nil), nil
}

// The fixture exercises transport and UI behavior; it is not a complete vendor shell.
func emulateTerminal(stream io.ReadWriter, deviceSession ports.Session, platform string) {
	view := ""
	prompt := func() string {
		name := "SIM-DEVICE"
		if s, ok := deviceSession.(*session); ok {
			s.m.mu.Lock()
			name = s.m.data.State.Sysname
			s.m.mu.Unlock()
		}
		if strings.HasPrefix(platform, "rgos") {
			return name + ">"
		}
		if view != "" {
			return "[" + name + view + "]"
		}
		return "<" + name + ">"
	}
	write := func(v string) bool { _, err := io.WriteString(stream, v); return err == nil }
	if !write("\x1b[36mNetWorkbench SIM terminal\x1b[0m\r\nSynthetic CLI fixture; unsupported commands return an error.\r\n" + prompt()) {
		return
	}
	reader := bufio.NewReader(stream)
	line, last, escape, pending := "", "", "", ""
	previousCR := false
	for {
		b, size, err := reader.ReadRune()
		if err != nil {
			return
		}
		if b == utf8.RuneError && size == 1 {
			continue
		}
		if escape != "" {
			escape += string(b)
			if escape == "\x1b[A" {
				line = last
				if !write("\r\x1b[2K" + prompt() + line) {
					return
				}
				escape = ""
			}
			if len(escape) >= 3 {
				escape = ""
			}
			continue
		}
		if b == 27 {
			escape = "\x1b"
			continue
		}
		if b == '\n' && previousCR {
			previousCR = false
			continue
		}
		previousCR = b == '\r'
		switch b {
		case 3, 26:
			line, pending = "", ""
			if b == 26 {
				view = ""
				deviceSession.Execute(context.Background(), domain.Step{Command: "return"})
			}
			if !write("^C\r\n" + prompt()) {
				return
			}
		case 8, 127:
			if len(line) > 0 {
				_, size := utf8.DecodeLastRuneInString(line)
				line = line[:len(line)-size]
				if !write("\r\x1b[2K" + prompt() + line) {
					return
				}
			}
		case '\t':
			for _, q := range commands.Queries(platform) {
				if strings.HasPrefix(q, line) {
					if !write(q[len(line):]) {
						return
					}
					line = q
					break
				}
			}
		case '\r', '\n':
			if !write("\r\n") {
				return
			}
			command := strings.TrimSpace(line)
			last, line = line, ""
			if command == "" {
				if !write(prompt()) {
					return
				}
				continue
			}
			if pending != "" {
				if strings.EqualFold(command, "y") || strings.EqualFold(command, "yes") {
					command = pending
				} else {
					command = ""
				}
				pending = ""
			} else if command == "save" {
				pending = "save force"
				if !write("Save current configuration? [Y/N]:") {
					return
				}
				continue
			}
			if command == "system-view" {
				view = "-system"
			}
			if command == "return" || command == "quit" {
				view = ""
			}
			if command == "" {
				if !write(prompt()) {
					return
				}
				continue
			}
			output, err := deviceSession.Execute(context.Background(), domain.Step{Command: command, Effect: "possible"})
			if err != nil {
				output = "% " + err.Error()
			}
			if output != "" && !write(strings.ReplaceAll(output, "\n", "\r\n")+"\r\n") {
				return
			}
			if !write(prompt()) {
				return
			}
		default:
			if !unicode.IsControl(b) && len(line)+size <= 4096 {
				line += string(b)
				if !write(string(b)) {
					return
				}
			}
		}
	}
}

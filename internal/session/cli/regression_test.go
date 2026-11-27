package cli

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"networkworkbench/internal/domain"
)

// A byte replay starts only after a command, then stays open at its prompt.
type replayStream struct {
	data     []byte
	fragment int
	ready    chan struct{}
	done     chan struct{}
	start    sync.Once
	stop     sync.Once
	writes   int
	short    bool
}

func newReplay(data string, fragment int) *replayStream {
	return &replayStream{data: []byte(data), fragment: fragment, ready: make(chan struct{}), done: make(chan struct{})}
}

func (s *replayStream) Read(p []byte) (int, error) {
	select {
	case <-s.ready:
	case <-s.done:
		return 0, io.EOF
	}
	if len(s.data) == 0 {
		<-s.done
		return 0, io.EOF
	}
	n := copy(p, s.data[:min(len(s.data), s.fragment)])
	s.data = s.data[n:]
	return n, nil
}

func (s *replayStream) Write(p []byte) (int, error) {
	s.writes++
	s.start.Do(func() { close(s.ready) })
	if s.short {
		return len(p) - 1, nil
	}
	return len(p), nil
}

func (s *replayStream) Close() error { s.stop.Do(func() { close(s.done) }); return nil }

func TestCancelledCommandNeverSent(t *testing.T) {
	stream := newReplay("<H3C>", 4096)
	s := New(stream)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.Execute(ctx, domain.Step{Command: "sysname CHANGED"}); err == nil {
		t.Fatal("cancelled operation succeeded")
	}
	if stream.writes != 0 {
		t.Fatal("a command was sent after its context was already cancelled")
	}
}

func TestShortCommandWritePoisonsSession(t *testing.T) {
	stream := newReplay("<H3C>", 4096)
	stream.short = true
	s := New(stream)
	defer s.Close()
	if _, err := s.Execute(context.Background(), domain.Step{Command: "display version"}); err == nil {
		t.Fatal("partial command was treated as successful")
	}
	if _, err := s.Execute(context.Background(), domain.Step{Command: "display version"}); err == nil {
		t.Fatal("stream with uncertain input was reused")
	}
	if stream.writes != 1 {
		t.Fatal("command was retried on a poisoned stream")
	}
}

func TestInvalidReplyRejectedBeforeSending(t *testing.T) {
	stream := newReplay("Continue? [Y/N]", 4096)
	s := New(stream)
	defer s.Close()
	_, err := s.Execute(context.Background(), domain.Step{Command: "reboot", Replies: []domain.Reply{{Pattern: "[", Answer: "y"}}})
	if err == nil || stream.writes != 0 {
		t.Fatalf("invalid interaction sent %d command(s): %v", stream.writes, err)
	}
}

func TestConfigurationPromptTextIsFragmentInvariant(t *testing.T) {
	for _, command := range []string{"display current-configuration", "display saved-configuration", "more flash:/startup.cfg", "show running-config"} {
		for _, value := range []string{"Contact username:", "Password:", "Press Enter to continue", "Continue? [Y/N]", "confirm?"} {
			first := command + "\r\ninterface GigabitEthernet1/0/1\r\n description " + value
			last := "\r\n#\r\n" + configTerminator(command) + "\r\n<H3C>"
			for _, size := range []int{1, len(first), 4096} {
				stream := newReplay(first+last, size)
				s := New(stream)
				s.timeout = time.Second
				out, err := s.Execute(context.Background(), domain.Step{Command: command})
				s.Close()
				if err != nil || !strings.Contains(out, "description "+value) || stream.writes != 1 {
					t.Fatalf("%s/%s fragment %d: %q %v writes=%d", command, value, size, out, err, stream.writes)
				}
			}
		}
	}
}

func TestUnexpectedLoginStillClosesReadSession(t *testing.T) {
	for _, text := range []string{"Password:", "Username:", "Login:", "Please input password:", "Press ENTER to continue", "Erase all disks? [Y/N]"} {
		s := New(newReplay(text, 1))
		s.timeout = time.Second
		_, err := s.Execute(context.Background(), domain.Step{Command: "display current-configuration"})
		closed := s.Closed()
		s.Close()
		if err == nil || !strings.Contains(err.Error(), "未声明") || !closed {
			t.Fatalf("unexpected prompt was not rejected: %q %v", text, err)
		}
	}
}

func TestNormalizeStringTerminatedOSC(t *testing.T) {
	if got := Normalize("before\x1b]0;window title\x1b\\after"); got != "beforeafter" {
		t.Fatalf("OSC title leaked into CLI text: %q", got)
	}
}

// Huawei's CLI can erase a formatting space with CSI 1 D between prompt
// characters. Dropping the escape alone leaves an unrecognizable prompt.
func TestHuaweiCursorLeftSpaceAcrossFragments(t *testing.T) {
	raw := "display version\r\nHuawei VRP\r\n<SW \x1b[1D>"
	for split := 0; split <= len(raw); split++ {
		n := normalizer{}
		n.append([]byte(raw[:split]))
		n.append([]byte(raw[split:]))
		if tail, _ := n.tail(); string(tail) != "<SW>" {
			t.Fatalf("split %d left a formatting space in prompt %q", split, tail)
		}
	}
	for _, size := range []int{1, 7, 4096} {
		s := New(newReplay(raw, size))
		s.timeout = time.Second
		out, err := s.Execute(context.Background(), domain.Step{Command: "display version"})
		s.Close()
		if err != nil || out != "Huawei VRP" {
			t.Fatalf("fragment %d: %q %v", size, out, err)
		}
	}
	for _, raw := range []string{"abc\x1b[1D", "abc \x1b[2D", "abc \x1b[1;2D", "abc \x1b[999999999999D"} {
		if strings.TrimSpace(Normalize(raw)) != "abc" {
			t.Fatalf("unsupported cursor operation corrupted text: %q", raw)
		}
	}
}

func TestControlSequencesAcrossEverySplit(t *testing.T) {
	raw := "\x1b]0;title\x1b\\\x1b[31m设备\x1b[0m\r\nabc\bD\r\n\x1b]52;ignored\a<H3C> \r\n\r\n"
	want := "设备\nabD\n<H3C> \n\n"
	for split := 0; split <= len(raw); split++ {
		n := normalizer{lineLimit: maxControlLine}
		if !n.append([]byte(raw[:split])) || !n.append([]byte(raw[split:])) || string(n.data) != want {
			t.Fatalf("split %d: %q", split, n.data)
		}
		tail, start := n.tail()
		if string(tail) != "<H3C>" || string(n.data[start:start+len(tail)]) != "<H3C>" {
			t.Fatalf("split %d: incorrect prompt tail %q", split, tail)
		}
	}
	n := normalizer{}
	for _, value := range []string{"a\n设备", "\b\b", "<H3C>", "\n", strings.Repeat("\n", 100000)} {
		n.append([]byte(value))
	}
	if tail, _ := n.tail(); string(tail) != "<H3C>" {
		t.Fatalf("tail lost after backspace/blank lines: %q", tail)
	}
}

func TestEmbeddedPromptAndExactTerminator(t *testing.T) {
	for _, tc := range []struct{ command, first, last string }{
		{"display version", "display version\r\n<H3C>\r\nincomplete", "\r\nlast output\r\n<H3C>"},
		{"show running-config", "show running-config\r\nweekend\r\nH3C#", "\r\nlast output\r\nend\r\nH3C#"},
		{"display version", "confirmation settings: disabled\r\nincomplete", "\r\nlast output\r\n<H3C>"},
	} {
		t.Run(tc.command+tc.first, func(t *testing.T) {
			s := New(newReplay(tc.first+tc.last, len(tc.first)))
			defer s.Close()
			s.timeout = time.Second
			out, err := s.Execute(context.Background(), domain.Step{Command: tc.command})
			if err != nil || !strings.Contains(out, "last output") {
				t.Fatalf("response was truncated or falsely rejected: %q %v", out, err)
			}
		})
	}
}

func TestOversizedLineClosesExchange(t *testing.T) {
	data := strings.Repeat("x", maxControlLine+1)
	s := New(newReplay(data+"\r\n<H3C>", 4096))
	defer s.Close()
	_, err := s.Execute(context.Background(), domain.Step{Command: "display version"})
	if err == nil || !strings.Contains(err.Error(), "64 KiB") {
		t.Fatalf("oversized line was not bounded: %v", err)
	}
	if Normalize(data) != data {
		t.Fatal("redaction formatting truncated an already collected long line")
	}
}

func TestPagerTextInConfigurationIsNotControl(t *testing.T) {
	for _, tc := range []struct{ command, marker, end, prompt string }{
		{"display current-configuration", "---- More ----", "return", "<H3C>"},
		{"display current-configuration", "---- More ----", "return", "<Huawei>"},
		{"show running-config", "--More--", "end", "Ruijie#"},
	} {
		prefix := tc.command + "\r\n description diagnostic " + tc.marker
		body := "description diagnostic " + tc.marker + "\n description literal " + tc.marker + " text\n" + tc.end
		data := prefix + "\r\n description literal " + tc.marker + " text\r\n" + tc.end + "\r\n" + tc.prompt
		for _, fragment := range []int{1, len(prefix), 4096} {
			stream := newReplay(data, fragment)
			s := New(stream)
			s.timeout = time.Second
			out, err := s.Execute(context.Background(), domain.Step{Command: tc.command})
			s.Close()
			if err != nil || out != body || stream.writes != 1 {
				t.Errorf("%s fragment=%d: output=%q writes=%d err=%v", tc.prompt, fragment, out, stream.writes, err)
			}
		}
	}
}

func BenchmarkExecuteFragmentedConfiguration(b *testing.B) {
	line := " description uplink to distribution switch\r\n"
	data := "display current-configuration\r\n" + strings.Repeat(line, (64<<10)/len(line)) + "return\r\n<H3C>"
	for _, fragment := range []int{64, 4096} {
		b.Run(fmt.Sprint(fragment), func(b *testing.B) {
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			for b.Loop() {
				s := New(newReplay(data, fragment))
				_, err := s.Execute(context.Background(), domain.Step{Command: "display current-configuration"})
				s.Close()
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkExecuteLargeConfiguration(b *testing.B) {
	for _, size := range []int{64 << 10, 1 << 20} {
		b.Run(map[int]string{64 << 10: "64KiB", 1 << 20: "1MiB"}[size], func(b *testing.B) {
			line := " description uplink to distribution switch\r\n"
			data := "display current-configuration\r\n" + strings.Repeat(line, size/len(line)) + "return\r\n<H3C>"
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				s := New(newReplay(data, 4096))
				s.timeout = time.Minute
				_, err := s.Execute(context.Background(), domain.Step{Command: "display current-configuration"})
				s.Close()
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

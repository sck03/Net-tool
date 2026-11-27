package simulator

import (
	"bytes"
	"context"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"networkworkbench/internal/domain"
)

type terminalRecorder struct {
	commands []string
	seen     chan struct{}
}

func (s *terminalRecorder) Execute(_ context.Context, step domain.Step) (string, error) {
	s.commands = append(s.commands, step.Command)
	s.seen <- struct{}{}
	return "", nil
}
func (s *terminalRecorder) Close() error { return nil }

func TestTerminalUTF8FragmentsBackspaceAndByteLimit(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	client.SetDeadline(time.Now().Add(5 * time.Second))
	recorder := &terminalRecorder{seen: make(chan struct{}, 2)}
	done := make(chan struct{})
	go func() { defer close(done); defer server.Close(); emulateTerminal(server, recorder, "comware5") }()
	var output bytes.Buffer
	readDone := make(chan struct{})
	go func() { io.Copy(&output, client); close(readDone) }()
	// Every UTF-8 sequence is deliberately split across transport writes.
	input := "description 中文测错\x7f试\r\n" + strings.Repeat("a", 4095) + "中\r"
	for _, b := range []byte(input) {
		if _, err := client.Write([]byte{b}); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		select {
		case <-recorder.seen:
		case <-time.After(5 * time.Second):
			t.Fatal("terminal command was not executed")
		}
	}
	client.Close()
	<-done
	<-readDone
	if len(recorder.commands) != 2 || recorder.commands[0] != "description 中文测试" || recorder.commands[1] != strings.Repeat("a", 4095) {
		t.Fatalf("UTF-8 or line limit damaged: %v", recorder.commands)
	}
	if !strings.Contains(output.String(), "description 中文测试") || strings.Contains(output.String(), "ä¸") {
		t.Fatalf("invalid echo: %.300s", output.String())
	}
}

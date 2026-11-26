package terminal

import (
	"bytes"
	"context"
	"io"
	"net"
	"sync"
	"testing"
	"time"
)

func waitOutput(t *testing.T, s *Session, cursor uint64) ([]byte, uint64) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		out, err := s.Read(cursor)
		if err != nil {
			t.Fatal(err)
		}
		if len(out.Data) > 0 {
			return out.Data, out.Cursor
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("output timeout")
	return nil, cursor
}

type completesAfterClose struct {
	done    chan struct{}
	started chan struct{}
	once    sync.Once
}

func (s *completesAfterClose) Read([]byte) (int, error) { <-s.done; return 0, io.EOF }
func (s *completesAfterClose) Write(p []byte) (int, error) {
	if s.started != nil {
		close(s.started)
	}
	<-s.done
	return len(p), nil
}
func (s *completesAfterClose) Close() error { s.once.Do(func() { close(s.done) }); return nil }

func TestCancelledSuccessfulReturnDoesNotReviveIdleTimer(t *testing.T) {
	stream := &completesAfterClose{done: make(chan struct{})}
	s := New(stream, nil)
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if err := s.Write(ctx, 1, []byte("input")); err == nil {
		t.Fatal("write returned success after the timeout closed its stream")
	}
	if s.idle.Stop() {
		t.Fatal("closed session retained an active idle timer")
	}
}

func TestCloseDuringWriteCannotReportSuccess(t *testing.T) {
	stream := &completesAfterClose{done: make(chan struct{}), started: make(chan struct{})}
	s := New(stream, nil)
	defer s.Close()
	result := make(chan error, 1)
	go func() { result <- s.Write(context.Background(), 1, []byte("input")) }()
	select {
	case <-stream.started:
	case <-time.After(time.Second):
		t.Fatal("write did not start")
	}
	s.Close()
	select {
	case err := <-result:
		if err == nil {
			t.Fatal("closed stream reported a successful input")
		}
	case <-time.After(time.Second):
		t.Fatal("close did not release write")
	}
}

func TestOutputStorageReuseAndReplay(t *testing.T) {
	s := &Session{space: make(chan struct{}, 1)}
	var cursor uint64
	data := bytes.Repeat([]byte("0123456789abcdef"), 512)
	for range 100 {
		s.appendOutput(data)
		out, err := s.Read(cursor)
		if err != nil || !bytes.Equal(out.Data, data) {
			t.Fatal("output corrupted", err)
		}
		replay, err := s.Read(cursor)
		if err != nil || !bytes.Equal(out.Data, replay.Data) || out.Cursor != replay.Cursor {
			t.Fatal("unacknowledged output was lost")
		}
		cursor = out.Cursor
		if _, err := s.Read(cursor); err != nil {
			t.Fatal(err)
		}
		if cap(s.buffer) != len(data) || s.head != 0 {
			t.Fatal("consumed storage was not reused", cap(s.buffer), s.head)
		}
	}
	// Reuse acknowledged front space without moving the remaining output.
	s.appendOutput(data)
	s.Read(cursor + uint64(len(data)/2))
	s.appendOutput(data[:len(data)/2])
	if cap(s.buffer) != len(data) || s.head != len(data)/2 {
		t.Fatal("partial acknowledgement caused unnecessary growth")
	}
}

func TestRawBytesCursorAndInputOrdering(t *testing.T) {
	client, server := net.Pipe()
	defer server.Close()
	s := New(client, nil)
	defer s.Close()
	data := []byte("login: \x1b[31m设备\x1b[0m\r\n[Y/N]")
	go func() {
		for _, b := range data {
			server.Write([]byte{b})
		}
	}()
	var got []byte
	var cursor uint64
	for len(got) < len(data) {
		chunk, next := waitOutput(t, s, cursor)
		got = append(got, chunk...)
		cursor = next
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("raw bytes changed: %q", got)
	}
	if _, err := s.Read(cursor + 1); err == nil {
		t.Fatal("accepted future cursor")
	}
	if _, err := s.Read(cursor); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Read(0); err == nil {
		t.Fatal("accepted consumed cursor")
	}
	input := []byte{3, 26, 27, '[', 'A', 127, '\r'}
	received := make(chan []byte, 1)
	go func() { b := make([]byte, len(input)); io.ReadFull(server, b); received <- b }()
	if err := s.Write(context.Background(), 1, input); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(<-received, input) {
		t.Fatal("input controls changed")
	}
	if err := s.Write(context.Background(), 1, input); err == nil {
		t.Fatal("duplicate input accepted")
	}
	if err := s.Write(context.Background(), 3, input); err == nil {
		t.Fatal("out of order input accepted")
	}
	if err := s.Resize(context.Background(), 0, 20); err == nil {
		t.Fatal("invalid size accepted")
	}
}

func TestBackpressureAndCancellation(t *testing.T) {
	client, server := net.Pipe()
	defer server.Close()
	s := New(client, nil)
	defer s.Close()
	data := bytes.Repeat([]byte("z"), MaxBuffered+32768)
	written := make(chan struct{})
	go func() { server.Write(data); close(written) }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		s.mu.Lock()
		n := s.pending
		s.mu.Unlock()
		if n == MaxBuffered {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("buffer did not fill")
		}
		time.Sleep(time.Millisecond)
	}
	select {
	case <-written:
		t.Fatal("producer was not backpressured")
	default:
	}
	var cursor uint64
	for cursor < uint64(len(data)) {
		b, next := waitOutput(t, s, cursor)
		if !bytes.Equal(b, bytes.Repeat([]byte("z"), len(b))) {
			t.Fatal("corrupt output")
		}
		cursor = next
	}
	<-written
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	if err := s.Write(ctx, 1, []byte("blocked")); err == nil {
		t.Fatal("blocked write not cancelled")
	}
	if err := s.Write(context.Background(), 1, []byte("retry")); err == nil {
		t.Fatal("closed stream reused")
	}
}

func TestFinalOutputAndResize(t *testing.T) {
	client, server := net.Pipe()
	var cols, rows int
	s := New(client, func(c, r int) error { cols, rows = c, r; return nil })
	defer s.Close()
	if err := s.Resize(context.Background(), 120, 45); err != nil || cols != 120 || rows != 45 {
		t.Fatal("resize failed", err)
	}
	go func() { server.Write([]byte("goodbye")); server.Close() }()
	b, cursor := waitOutput(t, s, 0)
	if string(b) != "goodbye" {
		t.Fatalf("%q", b)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		out, err := s.Read(cursor)
		if err != nil {
			t.Fatal(err)
		}
		if out.Closed {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("EOF not reported")
}

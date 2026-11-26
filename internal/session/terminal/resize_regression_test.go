package terminal

import (
	"context"
	"testing"
)

func TestSerialResizeHonorsSessionState(t *testing.T) {
	s := New(&completesAfterClose{done: make(chan struct{})}, nil)
	defer s.Close()
	if err := s.Resize(context.Background(), 80, 24); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.Resize(ctx, 80, 24); err == nil {
		t.Error("cancelled serial resize reported success")
	}
	s.Close()
	if err := s.Resize(context.Background(), 80, 24); err == nil {
		t.Error("closed serial resize reported success")
	}
}

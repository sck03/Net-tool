package terminal

import (
	"bytes"
	"math/rand/v2"
	"testing"
)

func TestOutputRingWrapGrowthAndReplay(t *testing.T) {
	s := &Session{space: make(chan struct{}, 1)}
	random := rand.New(rand.NewPCG(17, 29))
	var expected []byte
	var cursor uint64
	for step := range 1000 {
		// Small variable appends/acknowledgements force both wrapped reads and
		// growth while the logical data straddles the end of the backing array.
		if room := MaxBuffered - len(expected); room > 0 {
			n := 1 + random.IntN(min(room, 8192))
			data := make([]byte, n)
			for i := range data {
				data[i] = byte(step + i)
			}
			s.appendOutput(data)
			expected = append(expected, data...)
		}
		out, err := s.Read(cursor)
		if err != nil || !bytes.Equal(out.Data, expected[:min(len(expected), MaxRead)]) {
			t.Fatalf("step %d: output changed: %v", step, err)
		}
		replay, err := s.Read(cursor)
		if err != nil || !bytes.Equal(replay.Data, out.Data) || replay.Cursor != out.Cursor {
			t.Fatalf("step %d: unacknowledged data lost: %v", step, err)
		}
		ack := random.IntN(len(out.Data) + 1)
		cursor += uint64(ack)
		expected = expected[ack:]
		if _, err := s.Read(cursor); err != nil {
			t.Fatal(err)
		}
		if len(s.buffer) > MaxBuffered || s.pending != len(expected) {
			t.Fatal("buffer bounds changed")
		}
	}
	// Closed sessions must drain every remaining byte before reporting EOF.
	s.closed = true
	for len(expected) > 0 {
		out, err := s.Read(cursor)
		n := min(len(expected), MaxRead)
		if err != nil || !bytes.Equal(out.Data, expected[:n]) || out.Closed != (n == len(expected)) {
			t.Fatal("final output lost", err)
		}
		cursor = out.Cursor
		expected = expected[n:]
	}
}

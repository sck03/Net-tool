package terminal

import (
	"bytes"
	"testing"
)

// A slow renderer keeps nearly 1 MiB pending while acknowledging one page at a
// time. Include response copies, but exclude initial allocation and input setup.
func BenchmarkBufferedOutput(b *testing.B) {
	for _, backlog := range []int{MaxRead, MaxBuffered} {
		name := "small"
		if backlog == MaxBuffered {
			name = "saturated"
		}
		b.Run(name, func(b *testing.B) {
			s := &Session{space: make(chan struct{}, 1)}
			data := bytes.Repeat([]byte("x"), MaxRead)
			s.appendOutput(bytes.Repeat([]byte("x"), backlog))
			var cursor uint64
			b.ReportAllocs()
			b.SetBytes(MaxRead)
			b.ResetTimer()
			for b.Loop() {
				out, err := s.Read(cursor)
				if err != nil {
					b.Fatal(err)
				}
				cursor = out.Cursor
				if _, err := s.Read(cursor); err != nil {
					b.Fatal(err)
				}
				s.appendOutput(data)
			}
		})
	}
}

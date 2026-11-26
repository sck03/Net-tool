package application

import (
	"fmt"
	"testing"
)

func TestDeviceLeasesAreExclusiveAndReleased(t *testing.T) {
	s := New(nil, nil, nil, nil)
	defer s.Close()
	for i := range 2000 {
		id := fmt.Sprint(i)
		release, err := s.gate(id)
		if err != nil {
			t.Fatal(err)
		}
		if duplicate, err := s.gate(id); err == nil {
			duplicate()
			t.Fatal("duplicate lease admitted")
		}
		release()
	}
	if len(s.gates) != 0 {
		t.Fatalf("retained %d inactive device locks", len(s.gates))
	}
}

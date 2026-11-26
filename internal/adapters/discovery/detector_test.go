package discovery

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"networkworkbench/internal/domain"
)

type probeSession struct {
	firstErr error
	output   string
	calls    []string
}

func (*probeSession) Close() error { return nil }
func (s *probeSession) Execute(_ context.Context, step domain.Step) (string, error) {
	if step.Effect != "none" || len(step.Replies) != 0 {
		panic("discovery must be read-only and noninteractive")
	}
	s.calls = append(s.calls, step.Command)
	if len(s.calls) == 1 && s.firstErr != nil {
		return "", s.firstErr
	}
	return s.output, nil
}

func TestFallbackRequiresExplicitRejection(t *testing.T) {
	for _, firstErr := range []error{nil, fmt.Errorf("unsupported: %w", domain.ErrCommandRejected), context.DeadlineExceeded, errors.New("login prompt")} {
		s := &probeSession{firstErr: firstErr, output: "Ruijie Networks RGOS Software, Version 12.6(1)B0101"}
		platform, err := (Detector{}).Detect(context.Background(), s)
		fallback := errors.Is(firstErr, domain.ErrCommandRejected)
		if firstErr != nil && !fallback {
			if err == nil || len(s.calls) != 1 {
				t.Fatalf("unsafe retry after %v: %v %v", firstErr, s.calls, err)
			}
		} else if err != nil || platform != "rgos12" || len(s.calls) != 1+btoi(fallback) {
			t.Fatalf("discovery: %s %v %v", platform, s.calls, err)
		}
	}
	s := &probeSession{output: "H3C Comware Software, Version 9.0"}
	if _, err := (Detector{}).Detect(context.Background(), s); err == nil || len(s.calls) != 1 {
		t.Fatal("unknown successful version query was silently retried")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s.calls = nil
	if _, err := (Detector{}).Detect(ctx, s); !errors.Is(err, context.Canceled) || len(s.calls) != 0 {
		t.Fatal("cancelled discovery sent a command")
	}
}

func btoi(value bool) int {
	if value {
		return 1
	}
	return 0
}

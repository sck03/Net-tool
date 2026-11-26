package cli

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"networkworkbench/internal/domain"
)

func TestInterfaceViewPromptsAcrossFragments(t *testing.T) {
	for _, view := range []string{
		"[H3C-GigabitEthernet1/0/1]",
		"[~HUAWEI-GigabitEthernet0/0/1]",
		"[*HUAWEI-Eth-Trunk1]",
		"Ruijie(config-if-GigabitEthernet 1/1)#",
		"Ruijie(config-if-TenGigabitEthernet 0/1)#",
		"Ruijie(config-if-AggregatePort 1)#",
	} {
		for _, fragment := range []int{1, 7, 4096} {
			t.Run(fmt.Sprintf("%s/%d", view, fragment), func(t *testing.T) {
				query := "display clock"
				if strings.HasPrefix(view, "Ruijie") {
					query = "show clock"
				}
				s := New(newReplay(query+"\r\n12:34:56\r\n"+view, fragment))
				defer s.Close()
				s.timeout = 200 * time.Millisecond
				out, err := s.Execute(context.Background(), domain.Step{Command: query})
				if err != nil || out != "12:34:56" {
					t.Fatalf("view prompt not recognized: %q %v", out, err)
				}
			})
		}
	}
}

func TestPromptRejectsIncompleteOrEmbeddedViews(t *testing.T) {
	for _, text := range []string{
		"description Ruijie(config-if-GigabitEthernet 1/1)#",
		"Ruijie(config-if-GigabitEthernet 1/1)# extra",
		"Ruijie(config-if-GigabitEthernet\n1/1)#",
		"Ruijie(config-if-GigabitEthernet 1/1)",
		"Ruijie(config-if-GigabitEthernet 1/1)#\nreturn",
	} {
		if prompt.MatchString(text) {
			t.Fatalf("data mistaken for prompt: %q", text)
		}
	}
	first := "other(config-if-GigabitEthernet 1/1)#"
	stream := newReplay(first+"\r\nlast output\r\nRuijie(config-if-GigabitEthernet 1/1)#", len(first))
	s := New(stream)
	defer s.Close()
	s.host = "Ruijie"
	s.timeout = time.Second
	out, err := s.Execute(context.Background(), domain.Step{Command: "show clock"})
	if err != nil || !strings.Contains(out, "last output") {
		t.Fatalf("host binding changed: %q %v", out, err)
	}
}

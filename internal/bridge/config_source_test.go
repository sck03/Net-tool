package bridge

import (
	"networkworkbench/internal/application"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/session/cli"
	"strings"
	"testing"
	"unicode/utf8"
)

type sourceRepository struct {
	ports.Repository
	text  string
	reads int
}

func (s *sourceRepository) SnapshotSource(string, string) (string, error) {
	s.reads++
	return s.text, nil
}

func TestConfigSourcePagingRedactsWholeLinesAndBoundsTransfer(t *testing.T) {
	text := strings.Repeat("界🙂", 15000) + "\npassword " + strings.Repeat("secret", 14000) + "\nend"
	repo := &sourceRepository{text: text}
	service := application.New(repo, nil, nil, nil)
	defer service.Close()
	app, _ := New(service, Options{})
	var joined strings.Builder
	for page := 1; ; page++ {
		part, err := app.SnapshotSource("snapshot", "running", page)
		if err != nil {
			t.Fatal(err)
		}
		if !utf8.ValidString(part.Text) || len(part.Text) > configPageBytes || part.Page != page {
			t.Fatalf("invalid page: %+v", part)
		}
		joined.WriteString(part.Text)
		if page == part.Pages {
			break
		}
	}
	if joined.String() != cli.Redact(text) || strings.Contains(joined.String(), "secret") {
		t.Fatal("paging lost text or exposed secrets")
	}
	if repo.reads != 1 {
		t.Fatalf("source decoded %d times", repo.reads)
	}
	if _, err := app.SnapshotSource("snapshot", "running", 999); err == nil {
		t.Fatal("invalid page accepted")
	}
	app.configSource.clear()
	if _, err := app.SnapshotSource("snapshot", "running", 1); err != nil || repo.reads != 2 {
		t.Fatal("cache not invalidated", err)
	}
	repo.text = strings.Repeat("x", domain.MaxConfigBytes+1)
	if _, err := app.SnapshotSource("large", "running", 1); err == nil {
		t.Fatal("unbounded source accepted")
	}
	repo.text = ""
	part, err := app.SnapshotSource("empty", "running", 1)
	if err != nil || part.Pages != 1 || part.Text != "" {
		t.Fatal("empty source invalid", err)
	}
}

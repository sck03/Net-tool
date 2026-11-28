package bridge

import (
	"networkworkbench/internal/application"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/session/cli"
	"strings"
	"testing"
	"time"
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
		if !utf8.ValidString(part.Text) || len(part.Text) > textPageBytes || part.Page != page {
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

func TestTextPagingNormalizesInvalidUTF8BeforeSplitting(t *testing.T) {
	text := strings.Repeat("\x80", 2*textPageBytes) + "\npassword invalid-byte-secret\n" + strings.Repeat("界", textPageBytes)
	pages, err := newTextPages(text)
	if err != nil {
		t.Fatal(err)
	}
	var joined strings.Builder
	for n := 1; n < len(pages.offsets); n++ {
		page, err := pages.page(n)
		if err != nil || !utf8.ValidString(page.Text) || len(page.Text) > textPageBytes {
			t.Fatal("invalid text page", n, err)
		}
		joined.WriteString(page.Text)
	}
	if joined.String() != cli.Redact(strings.ToValidUTF8(text, "�")) || strings.Contains(joined.String(), "invalid-byte-secret") {
		t.Fatal("normalization lost visible text or exposed a secret")
	}
}

func TestConfigSourceIdleExpiryAndRefresh(t *testing.T) {
	repo := &sourceRepository{text: "fixture"}
	service := application.New(repo, nil, nil, nil)
	defer service.Close()
	app, _ := New(service, Options{})
	defer app.configSource.clear()
	if _, err := app.SnapshotSource("snapshot", "running", 1); err != nil {
		t.Fatal(err)
	}
	c := &app.configSource
	c.Lock()
	c.keepAlive(0)
	// The old callback may be waiting for this lock. Renewing must protect the
	// current pages even if stopping that callback is already too late.
	c.keepAlive(time.Hour)
	c.Unlock()
	time.Sleep(10 * time.Millisecond)
	if _, err := app.SnapshotSource("snapshot", "running", 1); err != nil || repo.reads != 1 {
		t.Fatal("old expiry cleared refreshed source", err)
	}
	c.Lock()
	c.keepAlive(time.Millisecond)
	c.Unlock()
	deadline := time.Now().Add(time.Second)
	for {
		c.Lock()
		empty := c.offsets == nil
		c.Unlock()
		if empty {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("idle source retained")
		}
		time.Sleep(time.Millisecond)
	}
	if _, err := app.SnapshotSource("snapshot", "running", 1); err != nil || repo.reads != 2 {
		t.Fatal("expired source could not reload", err)
	}
}

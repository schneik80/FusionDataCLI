package server

import (
	"bytes"
	"log/slog"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

// syncBuf is a goroutine-safe log sink: openBrowser logs from a goroutine.
type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (w *syncBuf) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.Write(p)
}

func (w *syncBuf) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.String()
}

// openWith runs openBrowser with the opener replaced by cmd and returns the
// first log line it writes.
func openWith(t *testing.T, cmd string) string {
	t.Helper()
	orig := browserCommand
	t.Cleanup(func() { browserCommand = orig })
	var gotURL string
	browserCommand = func(u string) *exec.Cmd {
		gotURL = u
		return exec.Command(cmd)
	}

	buf := &syncBuf{}
	s := &Server{logger: slog.New(slog.NewTextHandler(buf, nil))}
	s.openBrowser("0.0.0.0:8123")

	deadline := time.Now().Add(5 * time.Second)
	for buf.String() == "" && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if gotURL != "http://localhost:8123/" {
		t.Errorf("opener got %q, want http://localhost:8123/", gotURL)
	}
	return buf.String()
}

func TestOpenBrowser_Success(t *testing.T) {
	log := openWith(t, "true")
	if !strings.Contains(log, "level=INFO") || !strings.Contains(log, "opened the web UI") {
		t.Errorf("log = %q, want an INFO 'opened the web UI' line", log)
	}
}

// An opener that exits non-zero (xdg-open with no desktop session) must be
// reported as a failure with the URL, not as success.
func TestOpenBrowser_OpenerFails(t *testing.T) {
	log := openWith(t, "false")
	if !strings.Contains(log, "level=WARN") || !strings.Contains(log, "url=http://localhost:8123/") {
		t.Errorf("log = %q, want a WARN line carrying the URL", log)
	}
}

package logging

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedactionAndStructuredLogger(t *testing.T) {
	dir := t.TempDir()
	logger, closer, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("call failed", "authorization", "Bearer topsecretvalue", "api_key", "plainsecret", "endpoint", "https://api.example.com?api_key=querysecret", "error", "sk-abcdefghijk1234567890")
	_ = closer.Close()
	b, err := os.ReadFile(filepath.Join(dir, "viralmind.log"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, secret := range []string{"topsecretvalue", "plainsecret", "querysecret", "sk-abcdefghijk1234567890"} {
		if strings.Contains(s, secret) {
			t.Fatalf("secret %q leaked into log: %s", secret, s)
		}
	}
	if !strings.Contains(s, "[REDACTED]") {
		t.Fatalf("redaction marker absent: %s", s)
	}
}

func TestRedactCommonShapes(t *testing.T) {
	cases := []string{
		`Authorization: Bearer abcdefghijklmnop`,
		`{"apiKey":"secret-123456789","base":"x"}`,
		`https://host/v1?token=abc12345&x=1`,
		`client_secret=12345`,
	}
	for _, in := range cases {
		out := Redact(in)
		if out == in || !strings.Contains(out, "[REDACTED]") {
			t.Fatalf("not redacted: %q -> %q", in, out)
		}
	}
}

func TestRotatingWriterBoundsFiles(t *testing.T) {
	dir := t.TempDir()
	w, err := newRotating(dir, "test.log", 128, 3)
	if err != nil {
		t.Fatal(err)
	}
	line := []byte(strings.Repeat("x", 100) + "\n")
	for i := 0; i < 12; i++ {
		if _, err := w.Write(line); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) < 2 || len(entries) > 3 {
		t.Fatalf("rotated files count=%d want 2..3", len(entries))
	}
}

func TestRedactingHandlerAttrsAfterWith(t *testing.T) {
	var buf strings.Builder
	h := redactHandler{next: slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})}.WithAttrs([]slog.Attr{slog.String("password", "p"), slog.String("safe", "ok")})
	slog.New(h).InfoContext(context.Background(), "msg", "error", "Bearer abcdefghijklmnop")
	if strings.Contains(buf.String(), "abcdefghijklmnop") || strings.Contains(buf.String(), "password=p") {
		t.Fatalf("leak: %s", buf.String())
	}
}

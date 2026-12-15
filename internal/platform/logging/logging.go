package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	reAuth   = regexp.MustCompile(`(?i)(authorization\s*[:=]\s*)(?:bearer\s+)?[^\s,;]+`)
	reBearer = regexp.MustCompile(`(?i)(bearer\s+)[A-Za-z0-9._~+/=-]{8,}`)
	reJSON   = regexp.MustCompile(`(?i)("(?:api[_-]?key|authorization|token|secret|password|credential)"\s*:\s*")[^"]*"`)
	reKV     = regexp.MustCompile(`(?i)\b([a-z0-9_-]*(?:api[_-]?key|token|secret|password|authorization)[a-z0-9_-]*)\s*[:=]\s*[^\s"',;}]+`)
	reSk     = regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{8,}\b`)
)

// Redact removes common credential shapes from diagnostics. It is a defence in
// depth, not permission to log source text or complete model requests.
func Redact(s string) string {
	s = reJSON.ReplaceAllString(s, `${1}[REDACTED]"`)
	s = reAuth.ReplaceAllString(s, `${1}[REDACTED]`)
	s = reBearer.ReplaceAllString(s, `${1}[REDACTED]`)
	s = reKV.ReplaceAllString(s, `${1}=[REDACTED]`)
	s = reSk.ReplaceAllString(s, `[REDACTED]`)
	return s
}

func sensitiveKey(k string) bool {
	switch strings.ToLower(k) {
	case "api_key", "apikey", "authorization", "token", "secret", "password", "credential":
		return true
	}
	return false
}

type redactHandler struct{ next slog.Handler }

func (h redactHandler) Enabled(ctx context.Context, l slog.Level) bool { return h.next.Enabled(ctx, l) }
func (h redactHandler) Handle(ctx context.Context, r slog.Record) error {
	n := slog.NewRecord(r.Time, r.Level, Redact(r.Message), r.PC)
	r.Attrs(func(a slog.Attr) bool { n.AddAttrs(redactAttr(a)); return true })
	return h.next.Handle(ctx, n)
}
func (h redactHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	safe := make([]slog.Attr, len(attrs))
	for i, a := range attrs {
		safe[i] = redactAttr(a)
	}
	return redactHandler{next: h.next.WithAttrs(safe)}
}
func (h redactHandler) WithGroup(name string) slog.Handler {
	return redactHandler{next: h.next.WithGroup(name)}
}

func redactAttr(a slog.Attr) slog.Attr {
	a.Value = a.Value.Resolve()
	if a.Value.Kind() == slog.KindGroup {
		gs := a.Value.Group()
		for i := range gs {
			gs[i] = redactAttr(gs[i])
		}
		a.Value = slog.GroupValue(gs...)
		return a
	}
	if sensitiveKey(a.Key) {
		a.Value = slog.StringValue("[REDACTED]")
		return a
	}
	if a.Value.Kind() == slog.KindString {
		a.Value = slog.StringValue(Redact(a.Value.String()))
	}
	return a
}

type RotatingWriter struct {
	mu        sync.Mutex
	dir, base string
	maxBytes  int64
	maxFiles  int
	file      *os.File
	size      int64
	closed    bool
}

func newRotating(dir, base string, maxBytes int64, maxFiles int) (*RotatingWriter, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if maxBytes < 64 {
		maxBytes = 64
	}
	if maxFiles < 2 {
		maxFiles = 2
	}
	w := &RotatingWriter{dir: dir, base: base, maxBytes: maxBytes, maxFiles: maxFiles}
	if err := w.open(); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *RotatingWriter) path() string { return filepath.Join(w.dir, w.base) }

func (w *RotatingWriter) open() error {
	f, err := os.OpenFile(w.path(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	w.file = f
	w.size = st.Size()
	return nil
}

func (w *RotatingWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return 0, os.ErrClosed
	}
	if w.size > 0 && w.size+int64(len(p)) > w.maxBytes {
		if err := w.rotate(); err != nil {
			return 0, err
		}
	}
	n, err := w.file.Write(p)
	w.size += int64(n)
	return n, err
}

func (w *RotatingWriter) rotate() error {
	if w.file != nil {
		if err := w.file.Close(); err != nil {
			return err
		}
	}
	ext := filepath.Ext(w.base)
	stem := strings.TrimSuffix(w.base, ext)
	archive := filepath.Join(w.dir, stem+"-"+time.Now().UTC().Format("20060102T150405.000000000")+ext)
	if err := os.Rename(w.path(), archive); err != nil {
		return err
	}
	w.prune()
	return w.open()
}

func (w *RotatingWriter) prune() {
	entries, err := os.ReadDir(w.dir)
	if err != nil {
		return
	}
	ext := filepath.Ext(w.base)
	stem := strings.TrimSuffix(w.base, ext)
	var archives []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, stem+"-") && strings.HasSuffix(name, ext) {
			archives = append(archives, filepath.Join(w.dir, name))
		}
	}
	sort.Strings(archives)
	for len(archives) > w.maxFiles-1 {
		_ = os.Remove(archives[0])
		archives = archives[1:]
	}
}

func (w *RotatingWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil
	}
	w.closed = true
	if w.file != nil {
		return w.file.Close()
	}
	return nil
}

// New creates a rotating, JSON structured, redacting logger. Callers must close
// the returned io.Closer on application shutdown.
func New(dir string) (*slog.Logger, io.Closer, error) {
	w, err := newRotating(dir, "viralmind.log", 2<<20, 4)
	if err != nil {
		return nil, nil, fmt.Errorf("open app log: %w", err)
	}
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo})
	return slog.New(redactHandler{next: h}), w, nil
}

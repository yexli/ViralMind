package credentials

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDPAPIRoundTripAndNoPlaintextOnDisk(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s, err := NewDPAPIStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	secret := "sk-test-only-000000000000000000000000"
	if err := s.Set(ctx, "model_test_1", secret); err != nil {
		t.Fatalf("set: %v", err)
	}
	blob, err := os.ReadFile(filepath.Join(dir, "model_test_1.dpapi"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(blob), secret) {
		t.Fatal("plaintext secret present in DPAPI blob")
	}
	got, err := s.Get(ctx, "model_test_1")
	if err != nil || got != secret {
		t.Fatalf("round trip mismatch: err=%v match=%v", err, got == secret)
	}
	ok, err := s.Exists(ctx, "model_test_1")
	if err != nil || !ok {
		t.Fatalf("exists=%v err=%v", ok, err)
	}
	if err := s.Set(ctx, "model_test_1", "replacement-value"); err != nil {
		t.Fatal(err)
	}
	got, _ = s.Get(ctx, "model_test_1")
	if got != "replacement-value" {
		t.Fatal("overwrite failed")
	}
	if err := s.Delete(ctx, "model_test_1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(ctx, "model_test_1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after delete err=%v", err)
	}
	if _, err := s.Get(ctx, "../escape"); !errors.Is(err, ErrInvalidRef) {
		t.Fatalf("path traversal ref err=%v", err)
	}
	if err := s.Set(ctx, "bad ref", "x"); !errors.Is(err, ErrInvalidRef) {
		t.Fatal("invalid ref accepted")
	}
}

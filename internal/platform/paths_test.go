package platform

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

func TestResolvePathsCreatesOnlyDirectoryLayout(t *testing.T) {
	root := t.TempDir()
	p, err := ResolvePaths(filepath.Join(root, "profile"))
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{p.Root, p.DBDir, p.Assets, p.ProductAssets, p.Logs, p.Backups, p.Tmp, p.Credentials} {
		st, err := os.Stat(d)
		if err != nil || !st.IsDir() {
			t.Fatalf("directory missing: %s (%v)", d, err)
		}
	}
	if _, err := os.Stat(p.DBFile); !os.IsNotExist(err) {
		t.Fatalf("resolving paths must not create a database: %v", err)
	}
	bad := filepath.Join(root, "outside", "secret.txt")
	if _, err := p.WithinRoot(bad); !errors.Is(err, ErrUnsafePath) {
		t.Fatalf("path outside root accepted: %v", err)
	}
	inside, err := p.WithinRoot(filepath.Join(p.ProductAssets, "a.webp"))
	if err != nil || inside == "" {
		t.Fatalf("inside path rejected: %v", err)
	}
}

func TestDefaultRootUsesLocalAppData(t *testing.T) {
	base := t.TempDir()
	t.Setenv("LOCALAPPDATA", base)
	p, err := ResolvePaths("")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(base, "ViralMind")
	if filepath.Clean(p.Root) != filepath.Clean(want) {
		t.Fatalf("root=%s want=%s", p.Root, want)
	}
}

func TestInstanceLockIsExclusive(t *testing.T) {
	name := `Local\ViralMind.Test.` + uuid.NewString()
	a, err := AcquireInstanceLock(name)
	if err != nil {
		t.Fatalf("first lock: %v", err)
	}
	if _, err := AcquireInstanceLock(name); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("second lock err=%v", err)
	}
	a.Release()
	b, err := AcquireInstanceLock(name)
	if err != nil {
		t.Fatalf("lock after release: %v", err)
	}
	b.Release()
}

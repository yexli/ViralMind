package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Paths are the only locations for local application data. Installation files are read-only.
type Paths struct {
	Root          string
	DBDir         string
	DBFile        string
	Assets        string
	ProductAssets string
	Logs          string
	Backups       string
	Tmp           string
	Credentials   string
}

func defaultRoot() (string, error) {
	base := strings.TrimSpace(os.Getenv("LOCALAPPDATA"))
	if base == "" {
		d, err := os.UserCacheDir()
		if err != nil {
			return "", fmt.Errorf("resolve user data directory: %w", err)
		}
		base = d
	}
	return filepath.Join(base, "ViralMind"), nil
}

// ResolvePaths returns and creates the per-user data layout. rootOverride is
// intended for tests and explicit diagnostics only; normal app startup passes "".
func ResolvePaths(rootOverride string) (Paths, error) {
	var root string
	var err error
	if strings.TrimSpace(rootOverride) != "" {
		root, err = filepath.Abs(rootOverride)
	} else {
		root, err = defaultRoot()
	}
	if err != nil {
		return Paths{}, err
	}
	p := Paths{
		Root: root, DBDir: filepath.Join(root, "db"), DBFile: filepath.Join(root, "db", "viralmind.sqlite"),
		Assets: filepath.Join(root, "assets"), ProductAssets: filepath.Join(root, "assets", "products"),
		Logs: filepath.Join(root, "logs"), Backups: filepath.Join(root, "backups"), Tmp: filepath.Join(root, "tmp"),
		Credentials: filepath.Join(root, "credentials"),
	}
	for _, d := range []string{p.Root, p.DBDir, p.Assets, p.ProductAssets, p.Logs, p.Backups, p.Tmp, p.Credentials} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return Paths{}, fmt.Errorf("create data directory %s: %w", d, err)
		}
		_ = os.Chmod(d, 0o700) // no-op on some filesystems; Windows profile ACL remains the real boundary
	}
	return p, nil
}

var ErrUnsafePath = errors.New("path escapes ViralMind data root")

// WithinRoot verifies that candidate stays inside the application data root.
// Use it before serving, writing or opening any path derived from external data.
func (p Paths) WithinRoot(candidate string) (string, error) {
	absRoot, err := filepath.Abs(p.Root)
	if err != nil {
		return "", err
	}
	abs, err := filepath.Abs(candidate)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absRoot, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", ErrUnsafePath
	}
	return abs, nil
}

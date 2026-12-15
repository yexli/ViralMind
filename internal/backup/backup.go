package backup

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"viralmind/internal/platform"
	"viralmind/internal/store/sqlite"
)

const Format = "viralmind-backup"
const FormatVersion = 1
const manifestName = "manifest.json"
const dbEntry = "db/viralmind.sqlite"
const maxEntries = 10000
const maxTotalBytes = int64(2 << 30)
const maxEntryBytes = int64(512 << 20)

type FileRecord struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}
type Manifest struct {
	Format        string       `json:"format"`
	FormatVersion int          `json:"formatVersion"`
	AppVersion    string       `json:"appVersion,omitempty"`
	SchemaVersion int          `json:"schemaVersion"`
	CreatedAt     string       `json:"createdAt"`
	Files         []FileRecord `json:"files"`
}
type Result struct {
	Path          string `json:"path"`
	Size          int64  `json:"size"`
	SHA256        string `json:"sha256"`
	FileCount     int    `json:"fileCount"`
	SchemaVersion int    `json:"schemaVersion"`
	CreatedAt     string `json:"createdAt"`
}
type pendingRestore struct {
	ExtractDir string `json:"extractDir"`
	BackupPath string `json:"backupPath"`
	CreatedAt  string `json:"createdAt"`
}

func sha256File(p string) (string, int64, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func safeEntryName(name string) bool {
	if name == "" || strings.Contains(name, "\\") || strings.HasPrefix(name, "/") {
		return false
	}
	if path.Clean(name) != name || name == ".." || strings.HasPrefix(name, "../") {
		return false
	}
	return name == manifestName || name == dbEntry || strings.HasPrefix(name, "assets/")
}

// Create writes a consistent SQLite snapshot (VACUUM INTO) plus product image
// assets and a hash manifest. DPAPI credential files, logs and temp files are excluded.
func Create(ctx context.Context, db *sqlite.DB, paths platform.Paths, destination, appVersion string) (Result, error) {
	if strings.TrimSpace(destination) == "" {
		destination = filepath.Join(paths.Backups, "viralmind-backup-"+time.Now().UTC().Format("20060102-150405")+".zip")
	}
	if !strings.EqualFold(filepath.Ext(destination), ".zip") {
		destination += ".zip"
	}
	abs, err := filepath.Abs(destination)
	if err != nil {
		return Result{}, err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
		return Result{}, err
	}
	tmp, err := os.MkdirTemp(paths.Tmp, "backup-")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(tmp)
	snap := filepath.Join(tmp, "viralmind.sqlite")
	if err := db.BackupTo(ctx, snap); err != nil {
		return Result{}, fmt.Errorf("snapshot database: %w", err)
	}
	type item struct{ name, src string }
	items := []item{{dbEntry, snap}}
	err = filepath.WalkDir(paths.Assets, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, e := filepath.Rel(paths.Assets, p)
		if e != nil {
			return e
		}
		name := "assets/" + strings.TrimPrefix(filepath.ToSlash(rel), "/")
		if !safeEntryName(name) {
			return fmt.Errorf("unsafe asset name %q", name)
		}
		items = append(items, item{name, p})
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	if len(items)+1 > maxEntries {
		return Result{}, fmt.Errorf("backup has too many files")
	}
	sv, e := schemaOf(ctx, snap)
	if e != nil {
		return Result{}, e
	}
	m := Manifest{Format: Format, FormatVersion: FormatVersion, AppVersion: appVersion, SchemaVersion: sv, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano), Files: make([]FileRecord, 0, len(items))}
	var total int64
	for _, it := range items {
		h, n, e := sha256File(it.src)
		if e != nil {
			return Result{}, e
		}
		if n > maxEntryBytes {
			return Result{}, fmt.Errorf("backup file too large: %s", it.name)
		}
		total += n
		if total > maxTotalBytes {
			return Result{}, fmt.Errorf("backup too large")
		}
		m.Files = append(m.Files, FileRecord{Path: it.name, Size: n, SHA256: h})
	}
	mb, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return Result{}, err
	}
	out, err := os.CreateTemp(filepath.Dir(abs), ".viralmind-backup-*.tmp")
	if err != nil {
		return Result{}, err
	}
	outName := out.Name()
	defer func() { _ = out.Close(); _ = os.Remove(outName) }()
	zw := zip.NewWriter(out)
	w, _ := zw.CreateHeader(&zip.FileHeader{Name: manifestName, Method: zip.Deflate})
	_, e = w.Write(mb)
	if e != nil {
		zw.Close()
		return Result{}, e
	}
	for i, it := range items {
		w, e := zw.CreateHeader(&zip.FileHeader{Name: it.name, Method: zip.Deflate})
		if e != nil {
			zw.Close()
			return Result{}, e
		}
		f, e := os.Open(it.src)
		if e != nil {
			zw.Close()
			return Result{}, e
		}
		_, e = io.Copy(w, f)
		f.Close()
		if e != nil {
			zw.Close()
			return Result{}, e
		}
		_ = i
	}
	if err := zw.Close(); err != nil {
		return Result{}, err
	}
	if err := out.Sync(); err != nil {
		return Result{}, err
	}
	if err := out.Close(); err != nil {
		return Result{}, err
	}
	_ = os.Chmod(outName, 0o600)
	if err := os.Rename(outName, abs); err != nil {
		return Result{}, err
	}
	h, n, e := sha256File(abs)
	if e != nil {
		return Result{}, e
	}
	return Result{Path: abs, Size: n, SHA256: h, FileCount: len(items), SchemaVersion: m.SchemaVersion, CreatedAt: m.CreatedAt}, nil
}

func schemaOf(ctx context.Context, dbPath string) (int, error) {
	d, e := sqlite.Open(ctx, dbPath)
	if e != nil {
		return 0, e
	}
	defer d.Close()
	var check string
	if e := d.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&check); e != nil {
		return 0, e
	}
	if check != "ok" {
		return 0, fmt.Errorf("sqlite integrity check: %s", check)
	}
	return d.SchemaVersion(ctx)
}

func extractAndValidate(ctx context.Context, paths platform.Paths, zipPath string, maxSchema int) (Manifest, string, error) {
	var m Manifest
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return m, "", fmt.Errorf("open archive: %w", err)
	}
	defer zr.Close()
	if len(zr.File) > maxEntries {
		return m, "", errors.New("archive has too many entries")
	}
	files := map[string]*zip.File{}
	var total int64
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if !safeEntryName(f.Name) {
			return m, "", fmt.Errorf("unsafe archive path: %q", f.Name)
		}
		if _, dup := files[f.Name]; dup {
			return m, "", fmt.Errorf("duplicate archive entry: %s", f.Name)
		}
		if f.Mode()&os.ModeSymlink != 0 {
			return m, "", fmt.Errorf("symlink entry rejected: %s", f.Name)
		}
		if f.UncompressedSize64 > uint64(maxEntryBytes) {
			return m, "", fmt.Errorf("entry too large: %s", f.Name)
		}
		total += int64(f.UncompressedSize64)
		if total > maxTotalBytes {
			return m, "", errors.New("archive expands beyond size limit")
		}
		files[f.Name] = f
	}
	mf, ok := files[manifestName]
	if !ok {
		return m, "", errors.New("manifest.json missing")
	}
	if mf.UncompressedSize64 > 4<<20 {
		return m, "", errors.New("manifest too large")
	}
	rc, err := mf.Open()
	if err != nil {
		return m, "", err
	}
	mb, err := io.ReadAll(io.LimitReader(rc, 4<<20))
	rc.Close()
	if err != nil {
		return m, "", err
	}
	if err := json.Unmarshal(mb, &m); err != nil {
		return m, "", fmt.Errorf("manifest invalid: %w", err)
	}
	if m.Format != Format || m.FormatVersion != FormatVersion {
		return m, "", fmt.Errorf("unsupported backup format")
	}
	if m.SchemaVersion < 1 || m.SchemaVersion > maxSchema {
		return m, "", fmt.Errorf("backup schema v%d not compatible (current v%d)", m.SchemaVersion, maxSchema)
	}
	if len(m.Files) > maxEntries-1 {
		return m, "", errors.New("manifest too many files")
	}
	mfset := map[string]FileRecord{}
	var mtotal int64
	for _, r := range m.Files {
		if !safeEntryName(r.Path) || r.Path == manifestName {
			return m, "", fmt.Errorf("unsafe manifest path: %q", r.Path)
		}
		if _, d := mfset[r.Path]; d {
			return m, "", fmt.Errorf("duplicate manifest path")
		}
		mfset[r.Path] = r
		mtotal += r.Size
	}
	if mtotal > maxTotalBytes {
		return m, "", errors.New("manifest total too large")
	}
	if len(mfset)+1 != len(files) {
		return m, "", errors.New("manifest file list does not match archive")
	}
	if _, ok := mfset[dbEntry]; !ok {
		return m, "", errors.New("database entry missing")
	}
	for name, r := range mfset {
		f, ok := files[name]
		if !ok {
			return m, "", fmt.Errorf("archive missing %s", name)
		}
		if int64(f.UncompressedSize64) != r.Size {
			return m, "", fmt.Errorf("size mismatch: %s", name)
		}
	}
	dir, err := os.MkdirTemp(paths.Tmp, "restore-validate-")
	if err != nil {
		return m, "", err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	if err := extractFiles(dir, files, mfset); err != nil {
		cleanup()
		return m, "", err
	}
	if err := os.WriteFile(filepath.Join(dir, manifestName), mb, 0o600); err != nil {
		cleanup()
		return m, "", err
	}
	sv, err := schemaOf(ctx, filepath.Join(dir, filepath.FromSlash(dbEntry)))
	if err != nil {
		cleanup()
		return m, "", fmt.Errorf("verify database: %w", err)
	}
	if sv != m.SchemaVersion {
		cleanup()
		return m, "", fmt.Errorf("database schema v%d does not match manifest v%d", sv, m.SchemaVersion)
	}
	return m, dir, nil
}

func extractFiles(dir string, files map[string]*zip.File, rec map[string]FileRecord) error {
	for name, r := range rec {
		f := files[name]
		rc, err := f.Open()
		if err != nil {
			return err
		}
		outPath := filepath.Join(dir, filepath.FromSlash(name))
		if !strings.HasPrefix(outPath, dir+string(os.PathSeparator)) {
			rc.Close()
			return errors.New("path escaped restore dir")
		}
		if err := os.MkdirAll(filepath.Dir(outPath), 0o700); err != nil {
			rc.Close()
			return err
		}
		out, err := os.OpenFile(outPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			rc.Close()
			return err
		}
		h := sha256.New()
		n, err := io.Copy(io.MultiWriter(out, h), io.LimitReader(rc, maxEntryBytes+1))
		cerr := out.Close()
		rc.Close()
		if err != nil {
			return err
		}
		if cerr != nil {
			return cerr
		}
		if n > maxEntryBytes {
			return fmt.Errorf("entry too large: %s", name)
		}
		if n != r.Size {
			return fmt.Errorf("size mismatch: %s", name)
		}
		if hex.EncodeToString(h.Sum(nil)) != r.SHA256 {
			return fmt.Errorf("hash mismatch: %s", name)
		}
	}
	return nil
}

func Validate(ctx context.Context, paths platform.Paths, zipPath string, maxSchema int) (Manifest, error) {
	m, dir, err := extractAndValidate(ctx, paths, zipPath, maxSchema)
	if dir != "" {
		_ = os.RemoveAll(dir)
	}
	return m, err
}

func markerPath(paths platform.Paths) string {
	return filepath.Join(paths.Root, "pending-restore.json")
}

// PrepareRestore validates and extracts an archive, then records a pending restore
// marker. It never modifies the live database; the next startup applies the swap.
func PrepareRestore(ctx context.Context, paths platform.Paths, zipPath string, maxSchema int) (Manifest, error) {
	m, dir, err := extractAndValidate(ctx, paths, zipPath, maxSchema)
	if err != nil {
		return m, err
	}
	marker := pendingRestore{ExtractDir: dir, BackupPath: zipPath, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	b, _ := json.MarshalIndent(marker, "", "  ")
	tmp := markerPath(paths) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		_ = os.RemoveAll(dir)
		return m, err
	}
	if err := os.Rename(tmp, markerPath(paths)); err != nil {
		_ = os.Remove(tmp)
		_ = os.RemoveAll(dir)
		return m, err
	}
	return m, nil
}

func readPending(paths platform.Paths) (*pendingRestore, error) {
	b, e := os.ReadFile(markerPath(paths))
	if errors.Is(e, os.ErrNotExist) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	var p pendingRestore
	if e := json.Unmarshal(b, &p); e != nil {
		return nil, e
	}
	return &p, nil
}

// PendingRestore reports whether a validated restore waits for the next startup.
func PendingRestore(paths platform.Paths) bool {
	p, e := readPending(paths)
	return e == nil && p != nil
}

func verifyExtract(dir string, m Manifest) error {
	if !safeEntryName(dbEntry) {
		return errors.New("invalid db entry")
	}
	for _, r := range m.Files {
		p := filepath.Join(dir, filepath.FromSlash(r.Path))
		if !strings.HasPrefix(p, dir+string(os.PathSeparator)) {
			return errors.New("escaped extract path")
		}
		h, n, e := sha256File(p)
		if e != nil {
			return e
		}
		if n != r.Size || h != r.SHA256 {
			return fmt.Errorf("extracted file changed: %s", r.Path)
		}
	}
	return nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, e := os.Open(src)
	if e != nil {
		return e
	}
	defer in.Close()
	if e := os.MkdirAll(filepath.Dir(dst), 0o700); e != nil {
		return e
	}
	out, e := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, in)
	ce := out.Close()
	if e != nil {
		return e
	}
	return ce
}

// ApplyPendingRestore performs the startup swap: old db/assets are moved to a
// pre-restore directory inside backups (never deleted), validated archive files
// are copied in, and a failure attempts rollback to the old data.
func ApplyPendingRestore(ctx context.Context, paths platform.Paths, maxSchema int) (bool, error) {
	p, err := readPending(paths)
	if err != nil {
		return false, fmt.Errorf("read pending restore: %w", err)
	}
	if p == nil {
		return false, nil
	}
	rel, re := filepath.Rel(paths.Tmp, p.ExtractDir)
	if re != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return false, errors.New("pending restore extraction path is unsafe")
	}
	mb, e := os.ReadFile(filepath.Join(p.ExtractDir, manifestName))
	if e != nil {
		return false, e
	}
	var m Manifest
	if e := json.Unmarshal(mb, &m); e != nil {
		return false, e
	}
	if m.Format != Format || m.SchemaVersion < 1 || m.SchemaVersion > maxSchema {
		return false, errors.New("pending restore manifest is incompatible")
	}
	if e := verifyExtract(p.ExtractDir, m); e != nil {
		return false, e
	}
	rollback := filepath.Join(paths.Backups, "prerestore-"+time.Now().UTC().Format("20060102-150405")+"-"+uuid.NewString()[:8])
	if e := os.MkdirAll(rollback, 0o700); e != nil {
		return false, e
	}
	moved := []string{}
	swapBack := func() {
		_ = os.Remove(paths.DBFile)
		_ = os.Remove(paths.DBFile + "-wal")
		_ = os.Remove(paths.DBFile + "-shm")
		_ = os.RemoveAll(paths.Assets)
		for _, name := range moved {
			src := filepath.Join(rollback, name)
			dst := map[string]string{"db.sqlite": paths.DBFile, "db.sqlite-wal": paths.DBFile + "-wal", "db.sqlite-shm": paths.DBFile + "-shm", "assets": paths.Assets}[name]
			if dst != "" {
				_ = os.MkdirAll(filepath.Dir(dst), 0o700)
				_ = os.Rename(src, dst)
			}
		}
	}
	moveIf := func(src, dst, moveName string) error {
		if _, e := os.Stat(src); errors.Is(e, os.ErrNotExist) {
			return nil
		}
		if e != nil {
			return e
		}
		if e := os.Rename(src, dst); e != nil {
			return e
		}
		moved = append(moved, moveName)
		return nil
	}
	if e := moveIf(paths.DBFile, filepath.Join(rollback, "db.sqlite"), "db.sqlite"); e != nil {
		return false, e
	}
	if e := moveIf(paths.DBFile+"-wal", filepath.Join(rollback, "db.sqlite-wal"), "db.sqlite-wal"); e != nil {
		swapBack()
		return false, e
	}
	if e := moveIf(paths.DBFile+"-shm", filepath.Join(rollback, "db.sqlite-shm"), "db.sqlite-shm"); e != nil {
		swapBack()
		return false, e
	}
	if e := moveIf(paths.Assets, filepath.Join(rollback, "assets"), "assets"); e != nil {
		swapBack()
		return false, e
	}
	if e := copyFile(filepath.Join(p.ExtractDir, filepath.FromSlash(dbEntry)), paths.DBFile, 0o600); e != nil {
		swapBack()
		return false, e
	}
	if e := os.MkdirAll(paths.Assets, 0o700); e != nil {
		swapBack()
		return false, e
	}
	for _, r := range m.Files {
		if !strings.HasPrefix(r.Path, "assets/") {
			continue
		}
		dst := filepath.Join(paths.Assets, filepath.FromSlash(strings.TrimPrefix(r.Path, "assets/")))
		if e := copyFile(filepath.Join(p.ExtractDir, filepath.FromSlash(r.Path)), dst, 0o600); e != nil {
			swapBack()
			return false, e
		}
	}
	_ = os.Remove(markerPath(paths))
	_ = os.RemoveAll(p.ExtractDir)
	return true, nil
}

var _ = fs.ErrInvalid

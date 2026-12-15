//go:build windows

package credentials

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

var (
	modCrypt32    = syscall.NewLazyDLL("crypt32.dll")
	procProtect   = modCrypt32.NewProc("CryptProtectData")
	procUnprotect = modCrypt32.NewProc("CryptUnprotectData")
	modKernel32   = syscall.NewLazyDLL("kernel32.dll")
	procLocalFree = modKernel32.NewProc("LocalFree")
)

type dataBlob struct {
	size uint32
	data *byte
}

const cryptProtectUIForbidden = 0x1

// DPAPIStore stores per-user DPAPI-encrypted blobs under the app data directory.
// The database only receives opaque refs. Files never contain plaintext secrets.
type DPAPIStore struct {
	dir string
	mu  sync.Mutex
}

func NewDPAPIStore(dir string) (*DPAPIStore, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("credential directory is empty")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &DPAPIStore{dir: dir}, nil
}

func (s *DPAPIStore) file(ref string) (string, error) {
	if !ValidRef(ref) {
		return "", ErrInvalidRef
	}
	return filepath.Join(s.dir, ref+".dpapi"), nil
}

func (s *DPAPIStore) Set(ctx context.Context, ref, secret string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path, err := s.file(ref)
	if err != nil {
		return err
	}
	if secret == "" {
		return ErrEmptySecret
	}
	if len(secret) > 1<<20 {
		return errors.New("credential secret is too large")
	}
	blob, err := protect([]byte(secret))
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, blob, 0o600); err != nil {
		return fmt.Errorf("write credential: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(path)
		if err2 := os.Rename(tmp, path); err2 != nil {
			_ = os.Remove(tmp)
			return fmt.Errorf("replace credential: %w", err2)
		}
	}
	return nil
}

func (s *DPAPIStore) Get(ctx context.Context, ref string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	path, err := s.file(ref)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	blob, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("read credential: %w", err)
	}
	plain, err := unprotect(blob)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func (s *DPAPIStore) Delete(ctx context.Context, ref string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path, err := s.file(ref)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	err = os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (s *DPAPIStore) Exists(ctx context.Context, ref string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	path, err := s.file(ref)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func protect(data []byte) ([]byte, error) {
	var in dataBlob
	if len(data) > 0 {
		in = dataBlob{size: uint32(len(data)), data: &data[0]}
	}
	var out dataBlob
	r1, _, callErr := procProtect.Call(uintptr(unsafe.Pointer(&in)), 0, 0, 0, 0, cryptProtectUIForbidden, uintptr(unsafe.Pointer(&out)))
	runtime.KeepAlive(data)
	if r1 == 0 {
		return nil, fmt.Errorf("Windows DPAPI protect failed: %w", callErr)
	}
	return consumeBlob(out)
}

func unprotect(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("credential blob is empty")
	}
	in := dataBlob{size: uint32(len(data)), data: &data[0]}
	var out dataBlob
	r1, _, callErr := procUnprotect.Call(uintptr(unsafe.Pointer(&in)), 0, 0, 0, 0, cryptProtectUIForbidden, uintptr(unsafe.Pointer(&out)))
	runtime.KeepAlive(data)
	if r1 == 0 {
		return nil, fmt.Errorf("Windows DPAPI unprotect failed: %w", callErr)
	}
	return consumeBlob(out)
}

func consumeBlob(out dataBlob) ([]byte, error) {
	if out.data == nil || out.size == 0 {
		return nil, errors.New("DPAPI returned empty data")
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(out.data)))
	result := append([]byte(nil), unsafe.Slice(out.data, int(out.size))...)
	return result, nil
}

//go:build windows

package platform

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
)

var ErrAlreadyRunning = errors.New("ViralMind is already running in this desktop session")

// InstanceLock is a Windows named mutex held for the whole process lifetime.
type InstanceLock struct {
	handle windows.Handle
	name   string
}

func AcquireInstanceLock(name string) (*InstanceLock, error) {
	if name == "" {
		name = `Local\ViralMind.AI.v1.3.1.Instance`
	}
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateMutex(nil, false, p)
	if h != 0 && err != nil && errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		_ = windows.CloseHandle(h)
		return nil, ErrAlreadyRunning
	}
	if err != nil {
		if h != 0 {
			_ = windows.CloseHandle(h)
		}
		return nil, fmt.Errorf("create single-instance mutex: %w", err)
	}
	if h == 0 {
		return nil, errors.New("create single-instance mutex returned zero handle")
	}
	return &InstanceLock{handle: h, name: name}, nil
}

func (l *InstanceLock) Release() {
	if l == nil || l.handle == 0 {
		return
	}
	_ = windows.CloseHandle(l.handle)
	l.handle = 0
}

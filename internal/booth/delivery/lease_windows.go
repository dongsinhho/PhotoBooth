//go:build windows

package delivery

import (
	"errors"
	"fmt"
	"io"
	"runtime"

	"golang.org/x/sys/windows"
)

// Windows mutex ownership is tied to a native thread, so the owner goroutine
// remains pinned until release. Windows abandons the mutex on process death.
func acquireLANLease() (io.Closer, error) {
	type result struct {
		lease *windowsLANLease
		err   error
	}
	ready := make(chan result, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		name, err := windows.UTF16PtrFromString(`Global\PhotoBooth-LAN-Delivery-v1`)
		if err != nil {
			ready <- result{err: err}
			return
		}
		h, err := windows.CreateMutex(nil, false, name)
		if err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
			ready <- result{err: fmt.Errorf("open LAN coordination mutex: %w", err)}
			return
		}
		defer windows.CloseHandle(h)
		status, err := windows.WaitForSingleObject(h, 0)
		if err != nil {
			ready <- result{err: fmt.Errorf("acquire LAN coordination mutex: %w", err)}
			return
		}
		if status != windows.WAIT_OBJECT_0 && status != windows.WAIT_ABANDONED {
			ready <- result{err: errors.New("another process owns the LAN delivery lease")}
			return
		}
		// A privileged helper from a crashed process may still be running.
		// Do not proceed until its gate is free. The helper checks its parent
		// after acquiring the same gate, before changing firewall policy.
		if err := checkWindowsHelperGate(); err != nil {
			_ = windows.ReleaseMutex(h)
			ready <- result{err: err}
			return
		}
		lease := &windowsLANLease{release: make(chan chan error)}
		ready <- result{lease: lease}
		done := <-lease.release
		done <- windows.ReleaseMutex(h)
	}()
	r := <-ready
	if r.err != nil {
		return nil, r.err
	}
	return r.lease, nil
}

const windowsLANHelperGate = `Global\PhotoBooth-LAN-Helper-v1`

func checkWindowsHelperGate() error {
	name, err := windows.UTF16PtrFromString(windowsLANHelperGate)
	if err != nil {
		return err
	}
	h, err := windows.CreateMutex(nil, false, name)
	if err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return fmt.Errorf("open firewall helper gate: %w", err)
	}
	defer windows.CloseHandle(h)
	status, err := windows.WaitForSingleObject(h, 0)
	if err != nil || (status != windows.WAIT_OBJECT_0 && status != windows.WAIT_ABANDONED) {
		return errors.New("a previous firewall operation is still running")
	}
	return windows.ReleaseMutex(h)
}

type windowsLANLease struct{ release chan chan error }

func (l *windowsLANLease) Close() error {
	done := make(chan error, 1)
	l.release <- done
	return <-done
}

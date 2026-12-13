package util

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
	"unsafe"

	ps "github.com/mitchellh/go-ps"
	"golang.org/x/sys/windows"
)

type windowOwner struct {
	hwnd windows.HWND
	pid  uint32
}

func currentOwner() windowOwner {
	w := windowOwner{hwnd: windows.GetForegroundWindow()}
	if w.hwnd != 0 {
		if _, err := windows.GetWindowThreadProcessId(w.hwnd, &w.pid); err != nil {
			return windowOwner{}
		}
	}
	return w
}

// Callback slots are process-lifetime resources. EnumChildWindows is
// synchronous, so only its per-call PID collection travels through LPARAM.
var collectChildPID = windows.NewCallback(func(hwnd windows.HWND, ids *map[uint32]bool) uintptr {
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err == nil && pid != 0 {
		(*ids)[pid] = true
	}
	return 1
})

func childPIDs(hwnd windows.HWND) map[uint32]bool {
	ids := make(map[uint32]bool)
	windows.EnumChildWindows(hwnd, collectChildPID, unsafe.Pointer(&ids))
	return ids
}

// Store apps can play audio in a child process of ApplicationFrameHost.
// Use one process snapshot for the owner and all of its child windows.
func windowNames(w windowOwner) ([]string, error) {
	ids := childPIDs(w.hwnd)
	processes, err := ps.Processes()
	if err != nil {
		return nil, fmt.Errorf("list foreground applications: %w", err)
	}
	names := []string{""}
	for _, p := range processes {
		pid := uint32(p.Pid())
		if pid == w.pid {
			names[0] = p.Executable()
		} else if ids[pid] {
			names = append(names, p.Executable())
		}
	}
	if names[0] == "" {
		return nil, errors.New("foreground application exited")
	}
	return names, nil
}

type foregroundCache struct {
	mu      sync.Mutex
	window  windowOwner
	names   []string
	expires time.Time
}

var foreground foregroundCache
var errNoForeground = errors.New("no stable foreground window")

func (c *foregroundCache) lookup(owner func() windowOwner, resolve func(windowOwner) ([]string, error)) ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	w := owner()
	if w.hwnd != 0 && w.pid != 0 && w == c.window && time.Now().Before(c.expires) {
		return slices.Clone(c.names), nil
	}
	// Invalidate before lookup. Never reuse the previous app on failure.
	c.window = windowOwner{}
	c.names = nil
	if w.hwnd == 0 || w.pid == 0 {
		return nil, errNoForeground
	}
	names, err := resolve(w)
	if err != nil {
		return nil, err
	}
	if len(names) == 0 || owner() != w {
		return nil, errNoForeground
	}
	c.window = w
	c.names = names
	c.expires = time.Now().Add(40 * time.Millisecond)
	return slices.Clone(names), nil
}

func getCurrentWindowProcessNames() ([]string, error) {
	return foreground.lookup(currentOwner, windowNames)
}

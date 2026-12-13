package util

import (
	"errors"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

func TestForegroundCache(t *testing.T) {
	a, b := windowOwner{1, 10}, windowOwner{2, 20}
	current := a
	owner := func() windowOwner { return current }
	var c foregroundCache
	calls := 0
	var fail, change bool
	resolve := func(w windowOwner) ([]string, error) {
		calls++
		if fail {
			return nil, errors.New("closed")
		}
		if change {
			current = b
		}
		if w == a {
			return []string{"Game.exe"}, nil
		}
		return []string{"Browser.exe"}, nil
	}
	check := func(want string) {
		t.Helper()
		got, err := c.lookup(owner, resolve)
		if want == "" {
			if err == nil || len(got) != 0 {
				t.Fatalf("expected no target, got %v %v", got, err)
			}
			return
		}
		if err != nil || len(got) != 1 || got[0] != want {
			t.Fatalf("want %q, got %v %v", want, got, err)
		}
		got[0] = "caller edit"
	}
	check("Game.exe")
	c.expires = time.Now().Add(time.Hour)
	check("Game.exe")
	if calls != 1 {
		t.Fatal("missed cache hit")
	}
	current = b
	check("Browser.exe")
	current = windowOwner{2, 10}
	fail = true
	check("")
	check("")
	fail = false
	current = windowOwner{2, 0}
	check("")
	current = windowOwner{}
	check("")
	current = a
	change = true
	check("")
	change = false
	check("Browser.exe")
	c.expires = time.Time{}
	fail = true
	check("")
	check("")
}

func TestForegroundConcurrentCopies(t *testing.T) {
	var c foregroundCache
	owner := func() windowOwner { return windowOwner{1, 10} }
	resolve := func(windowOwner) ([]string, error) { return []string{"App.exe"}, nil }
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 500 {
				got, err := c.lookup(owner, resolve)
				if err != nil || len(got) != 1 || got[0] != "App.exe" {
					t.Error("shared mutable cache result")
					return
				}
				got[0] = "changed"
			}
		}()
	}
	wg.Wait()
}

func TestForegroundCallbackStress(t *testing.T) {
	// Hidden test windows exercise the real Windows callback without changing focus.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class, err := windows.UTF16PtrFromString("STATIC")
	if err != nil {
		t.Fatal(err)
	}
	parent := win.CreateWindowEx(0, class, nil, win.WS_POPUP, 0, 0, 1, 1, 0, 0, 0, nil)
	if parent == 0 {
		t.Fatal("could not create hidden window")
	}
	defer win.DestroyWindow(parent)
	child := win.CreateWindowEx(0, class, nil, win.WS_CHILD, 0, 0, 1, 1, parent, 0, 0, nil)
	if child == 0 {
		t.Fatal("could not create child")
	}
	w := windowOwner{windows.HWND(parent), uint32(os.Getpid())}
	owner := func() windowOwner { return w }
	resolve := func(w windowOwner) ([]string, error) {
		if ids := childPIDs(w.hwnd); len(ids) != 1 || !ids[w.pid] {
			t.Fatalf("bad enumeration: %v", ids)
		}
		return []string{"test.exe"}, nil
	}
	if names, err := windowNames(w); err != nil || len(names) != 1 {
		t.Fatalf("process lookup: %v %v", names, err)
	}
	var c foregroundCache
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	for range 10000 {
		c.expires = time.Time{}
		if _, err := c.lookup(owner, resolve); err != nil {
			t.Fatal(err)
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	t.Logf("10,000 native child enumerations with forced cache misses, post-GC Go heap delta %+d bytes", int64(after.HeapAlloc)-int64(before.HeapAlloc))
}

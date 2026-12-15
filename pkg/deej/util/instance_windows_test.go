package util

import (
	"strings"
	"testing"
)

func TestInstanceLockScopeAndRelease(t *testing.T) {
	dir := t.TempDir()
	release, err := AcquireInstance(dir)
	if err != nil {
		t.Fatal(err)
	}
	duplicate, err := AcquireInstance(strings.ToUpper(dir))
	if duplicate != nil {
		duplicate()
	}
	if !InstanceAlreadyRunning(err) {
		release()
		t.Fatalf("second mixer lock: %v", err)
	}
	settings, err := AcquireInstance(dir + "|ui")
	release()
	if err != nil {
		t.Fatal(err)
	}
	defer settings()
	again, err := AcquireInstance(dir)
	if err != nil {
		t.Fatal(err)
	}
	again()
}

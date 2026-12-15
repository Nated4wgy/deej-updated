package util

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"
	"time"
)

var reportName = regexp.MustCompile(`^(mixer|settings)-[0-9]{8}T[0-9]{6}\.[0-9]{9}Z-[a-zA-Z0-9._-]+\.log$`)
var versionUnsafe = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

// StartCrashLog runs after the per-role single-instance lock is acquired.
// The runtime duplicates the file descriptor and writes only on a fatal
// error. Do not disable it in a deferred call: that would run before the
// runtime prints the panic. The next start clears unused empty files.
func StartCrashLog(root, role, version string) error {
	if role != "mixer" && role != "settings" {
		return fmt.Errorf("unknown crash log role")
	}
	dir := filepath.Join(root, "logs", "crashes")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if err := pruneReports(dir, role); err != nil {
		return err
	}
	version = versionUnsafe.ReplaceAllString(version, "_")
	if len(version) > 64 {
		version = version[:64]
	}
	if version == "" {
		version = "development"
	}
	stamp := time.Now().UTC().Format("20060102T150405.000000000Z")
	file, err := os.OpenFile(filepath.Join(dir, role+"-"+stamp+"-"+version+".log"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer file.Close()
	return debug.SetCrashOutput(file, debug.CrashOptions{})
}

// ReadDir sorts by filename. The timestamp sorts newest first after reversal.
func pruneReports(dir, role string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	slices.Reverse(entries)
	kept := 0
	for _, entry := range entries {
		match := reportName.FindStringSubmatch(entry.Name())
		if match == nil || match[1] != role || !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		if info.Size() > 0 && kept < 3 {
			kept++
			continue
		}
		// A locked old report should not prevent new crash reporting.
		_ = os.Remove(filepath.Join(dir, entry.Name()))
	}
	return nil
}

// CrashNotice records the reports shown when Settings loaded. A later
// crash must not be dismissed by a click in an already open window.
type CrashNotice struct {
	dir     string
	reports []string
	Pending bool
}

func ReadCrashNotice(root string) (CrashNotice, error) {
	dir := filepath.Join(root, "logs", "crashes")
	n := CrashNotice{dir: dir}
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return n, nil
	}
	if err != nil {
		return n, err
	}
	for _, entry := range entries {
		if !reportName.MatchString(entry.Name()) || !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return n, err
		}
		if info.Mode().IsRegular() && info.Size() > 0 {
			n.reports = append(n.reports, entry.Name())
		}
	}
	if len(n.reports) == 0 {
		return n, nil
	}
	data, err := os.ReadFile(filepath.Join(dir, ".deej-seen"))
	if err != nil && !os.IsNotExist(err) {
		return n, err
	}
	seen := strings.Fields(string(data))
	for _, name := range n.reports {
		if !slices.Contains(seen, name) {
			n.Pending = true
			break
		}
	}
	return n, nil
}

func (n *CrashNotice) Dismiss() error {
	if !n.Pending {
		return nil
	}
	if err := writePreference(n.dir, ".deej-seen", strings.Join(n.reports, "\n")); err != nil {
		return err
	}
	n.Pending = false
	return nil
}

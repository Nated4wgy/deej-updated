package util

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestWorkerCrashLog(t *testing.T) {
	if dir := os.Getenv("DEEJ_TEST_CRASH_CHILD"); dir != "" {
		if err := StartCrashLog(dir, "mixer", "test/version"); err != nil {
			t.Fatal(err)
		}
		go func() { panic("test worker failed") }()
		select {}
	}
	root := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestWorkerCrashLog$")
	cmd.Env = append(os.Environ(), "DEEJ_TEST_CRASH_CHILD="+root, "GOTRACEBACK=single")
	if err := cmd.Run(); err == nil {
		t.Fatal("worker failure was swallowed")
	}
	if notice, err := ReadCrashNotice(root); err != nil || !notice.Pending {
		t.Fatal("missing report")
	}
	files, err := filepath.Glob(filepath.Join(root, "logs", "crashes", "mixer-*-test_version.log"))
	if err != nil || len(files) != 1 {
		t.Fatalf("report files: %v %v", files, err)
	}
	if !reportName.MatchString(filepath.Base(files[0])) {
		t.Fatalf("generated report cannot be retained: %s", files[0])
	}
	data, err := os.ReadFile(files[0])
	if err != nil || len(data) == 0 || !bytes.Contains(data, []byte("test worker failed")) || !bytes.Contains(data, []byte("TestWorkerCrashLog")) {
		t.Fatal("missing panic and stack")
	}
}

func TestCrashLogRetention(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "logs", "crashes")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("mixer-20261213T000000.000000000Z-dev.log", "")
	write("notes.txt", "keep")
	if notice, err := ReadCrashNotice(root); err != nil || notice.Pending {
		t.Fatal("empty file reported as a crash")
	}
	for _, day := range []string{"01", "02", "03", "04"} {
		write("mixer-202612"+day+"T000000.000000000Z-dev.log", "report")
	}
	write("settings-20261212T000000.000000000Z-dev.log", "")
	if err := pruneReports(dir, "mixer"); err != nil {
		t.Fatal(err)
	}
	// A clean launch contributes an empty file, never a retention slot.
	for i := 0; i < 5; i++ {
		write("mixer-20261214T000000.000000000Z-dev.log", "")
		if err := pruneReports(dir, "mixer"); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 5 || entries[0].Name() != "mixer-20261202T000000.000000000Z-dev.log" {
		t.Fatalf("wrong reports retained: %v", entries)
	}
}

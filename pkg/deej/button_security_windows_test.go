package deej

import (
	"encoding/json"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"path/filepath"
	"strings"
	"testing"
)

func TestButtonPrivacy(t *testing.T) {
	for _, name := range []string{`\\example.invalid\share\app.exe`, `\\?\UNC\example.invalid\share\app.exe`, `//example.invalid/share/app.exe`} {
		if LocalAppDrive(name) {
			t.Fatal("network path accepted")
		}
	}
	path := filepath.Join(t.TempDir(), "Private Test Folder", "missing.exe")
	if !LocalAppDrive(path) {
		t.Fatal("local app rejected")
	}
	core, logs := observer.New(zap.WarnLevel)
	m := &sessionMap{logger: zap.New(core).Sugar()}
	m.setButtonError(runSystemButtonAction(ButtonAction{Kind: "open_app", Value: path}))
	data, err := json.Marshal(m.Status())
	if err != nil || logs.Len() != 1 || !strings.Contains(string(data), "unavailable") {
		t.Fatal(string(data), err)
	}
	fields, _ := json.Marshal(logs.All()[0].ContextMap())
	if strings.Contains(string(data)+string(fields), "Private Test Folder") {
		t.Fatal("button path in diagnostics")
	}
}

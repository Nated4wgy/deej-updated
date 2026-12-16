package settingsui

import (
	"github.com/omriharel/deej/pkg/deej"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveOnlyReferencedPreviews(t *testing.T) {
	dir := t.TempDir()
	s := service{filename: filepath.Join(dir, "config.yaml"), startup: &fakeStartup{}}
	var keys []string
	for i := 1; i <= 3; i++ {
		data := make([]byte, deej.SaverFrameSize)
		data[0] = byte(80 + i)
		key := deej.SettingsRevision(data)
		if err := s.stageGIF(importedGIF{Key: key, Data: data}); err != nil {
			t.Fatal(err)
		}
		keys = append(keys, key)
	}
	cfg := deej.DefaultSettings()
	cfg.Display.SaverKey = keys[0]
	p := deej.MixerProfile{Name: "Other", SliderMapping: cfg.SliderMapping, Buttons: cfg.Buttons, Display: cfg.Display}
	p.Display.SaverKey = keys[1]
	cfg.Profiles = []deej.MixerProfile{p}
	if _, err := s.save(saveRequest{Settings: cfg, ExpectedRevision: "stale"}); err == nil {
		t.Fatal("stale save accepted")
	}
	if _, err := os.Stat(filepath.Join(dir, "savers")); !os.IsNotExist(err) {
		t.Fatal("conflict wrote GIFs")
	}
	if _, err := s.save(saveRequest{Settings: cfg}); err != nil {
		t.Fatal(err)
	}
	for i, k := range keys {
		_, err := deej.ReadSaver(s.filename, k)
		if (err == nil) != (i < 2) {
			t.Fatalf("preview %d: %v", i, err)
		}
	}
}

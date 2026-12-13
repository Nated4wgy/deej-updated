package settingsui

import (
	"github.com/omriharel/deej/pkg/deej"
	"path/filepath"
	"testing"
)

func TestBundledScreensavers(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "assets", "screensavers")
	files, err := filepath.Glob(filepath.Join(dir, "*.gif"))
	if err != nil || len(files) < 9 {
		t.Fatalf("found %d animations: %v", len(files), err)
	}
	seen := map[string]bool{}
	config := filepath.Join(t.TempDir(), "config.yaml")
	for _, path := range files {
		result, err := importGIF(config, path)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if seen[result.Key] || len(result.Data) < 2*deej.SaverFrameSize {
			t.Fatalf("duplicate or static animation: %s", path)
		}
		seen[result.Key] = true
		t.Logf("%s: %d frames", result.Name, len(result.Data)/deej.SaverFrameSize)
	}
}

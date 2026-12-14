package deej

import (
	"os"
	"testing"
	"time"

	"github.com/lxn/win"
	"go.uber.org/zap"
)

// Opt in on a desktop with the executable icon embedded in the test binary.
// Only send menu messages to our own test window. Never run the selected command.
func TestTrayInteraction(t *testing.T) {
	if os.Getenv("DEEJ_TRAY_SMOKE") != "1" {
		t.Skip("requires a desktop and icon resource")
	}
	d := &Deej{serial: &SerialIO{}, logger: zap.NewNop().Sugar(), version: "dev-precision-tray"}
	results := make(chan []trayAction, 1)
	if !d.runPlatformTray(func(actions <-chan trayAction) {
		defer d.closeTray()
		hwnd := win.FindWindow(trayText("DeejPrecisionTray"), nil)
		var pid uint32
		win.GetWindowThreadProcessId(hwnd, &pid)
		if hwnd == 0 || int(pid) != os.Getpid() {
			results <- nil
			return
		}
		var got []trayAction
		for i := 1; i <= 4; i++ {
			win.PostMessage(hwnd, trayEvent, 0, win.WM_RBUTTONUP)
			time.Sleep(250 * time.Millisecond)
			steps := i
			if highContrast() {
				steps++
			} // The stock menu has a disabled text header.
			for j := 0; j < steps; j++ {
				win.PostMessage(hwnd, win.WM_KEYDOWN, win.VK_DOWN, 1)
			}
			win.PostMessage(hwnd, win.WM_KEYDOWN, win.VK_RETURN, 1)
			select {
			case id := <-actions:
				got = append(got, id)
			case <-time.After(1500 * time.Millisecond):
				win.PostMessage(hwnd, win.WM_CANCELMODE, 0, 0)
				results <- got
				return
			}
		}
		results <- got
	}) {
		t.Fatal("tray did not initialise")
	}
	got := <-results
	for i, id := range []trayAction{traySettings, trayRefresh, trayReconnect, trayQuit} {
		if i >= len(got) || got[i] != id {
			t.Fatalf("unexpected tray actions %v", got)
		}
	}
}

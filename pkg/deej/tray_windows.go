package deej

import (
	"os"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/lxn/win"
	"github.com/omriharel/deej/pkg/deej/util"
	"golang.org/x/sys/windows"
)

const trayEvent = win.WM_APP + 21

func trayText(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

// One hidden top-level owner receives Explorer's TaskbarCreated broadcast.
// The tray thread owns the popup and all drawing resources.
func (d *Deej) runPlatformTray(ready func(<-chan trayAction)) bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	inst := win.GetModuleHandle(nil)
	ic := win.ExtractIcon(inst, trayText(exe), 0)
	if ic <= 1 {
		return false
	}
	defer win.DestroyIcon(ic)
	restart := win.RegisterWindowMessage(trayText("TaskbarCreated"))
	nid := win.NOTIFYICONDATA{UID: 1, UFlags: win.NIF_MESSAGE | win.NIF_ICON | win.NIF_TIP, HIcon: ic, UCallbackMessage: trayEvent}
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	copy(nid.SzTip[:], syscall.StringToUTF16("Deej"))
	actions := make(chan trayAction, 8)
	var popup *trayPopup
	started := false
	proc := func(h win.HWND, msg uint32, wp, lp uintptr) uintptr {
		switch msg {
		case trayEvent:
			if popup == nil && (lp == win.WM_LBUTTONUP || lp == win.WM_RBUTTONUP || lp == win.WM_CONTEXTMENU) {
				var p win.POINT
				if !win.GetCursorPos(&p) {
					return 0
				}
				win.SetWindowPos(h, 0, p.X, p.Y, 1, 1, win.SWP_NOACTIVATE|win.SWP_NOZORDER)
				popup = newTrayPopup(win.GetDpiForWindow(h), d.version, d.serial.Status().Connected)
				popup.dark = util.InterfaceTheme(mustWorkingDirectory()) == "dark"
				id := popup.show(h, p)
				popup = nil
				if id >= traySettings && id <= trayQuit {
					select {
					case actions <- id:
					default:
						d.logger.Warn("Tray action queue busy")
					}
				}
			}
			return 0
		case win.WM_MEASUREITEM:
			if popup != nil && wp == 0 && lp != 0 {
				// LPARAM holds the address of a Windows-owned structure for this message.
				m := *(**win.MEASUREITEMSTRUCT)(unsafe.Pointer(&lp))
				if popup.measure(m) {
					return 1
				}
			}
		case win.WM_DRAWITEM:
			if popup != nil && wp == 0 && lp != 0 {
				item := *(**win.DRAWITEMSTRUCT)(unsafe.Pointer(&lp))
				if popup.draw(item) {
					return 1
				}
			}
		case win.WM_CLOSE:
			win.DestroyWindow(h)
			return 0
		case win.WM_DESTROY:
			win.Shell_NotifyIcon(win.NIM_DELETE, &nid)
			if started {
				win.PostQuitMessage(0)
			}
			return 0
		case win.WM_ENDSESSION:
			if wp != 0 {
				win.Shell_NotifyIcon(win.NIM_DELETE, &nid)
			}
		case restart:
			if restart != 0 && nid.HWnd != 0 {
				win.Shell_NotifyIcon(win.NIM_ADD, &nid)
			}
		}
		return win.DefWindowProc(h, msg, wp, lp)
	}
	name := trayText("DeejPrecisionTray")
	wc := win.WNDCLASSEX{LpfnWndProc: windows.NewCallback(proc), HInstance: inst, LpszClassName: name}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if win.RegisterClassEx(&wc) == 0 {
		return false
	}
	defer win.UnregisterClass(name)
	hwnd := win.CreateWindowEx(win.WS_EX_TOOLWINDOW, name, name, win.WS_POPUP, 0, 0, 1, 1, 0, 0, inst, nil)
	if hwnd == 0 {
		return false
	}
	nid.HWnd = hwnd
	if !win.Shell_NotifyIcon(win.NIM_ADD, &nid) {
		win.DestroyWindow(hwnd)
		return false
	}
	started = true
	done := make(chan struct{})
	d.closeTray = func() {
		if win.PostMessage(hwnd, win.WM_CLOSE, 0, 0) != 0 {
			<-done
		}
	}
	go ready(actions)
	var msg win.MSG
	for win.GetMessage(&msg, 0, 0, 0) > 0 {
		win.TranslateMessage(&msg)
		win.DispatchMessage(&msg)
	}
	close(done)
	return true
}

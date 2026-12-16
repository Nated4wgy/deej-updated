package deej

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	ole "github.com/go-ole/go-ole"
	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

// LocalAppDrive checks the drive before browsing results are accepted and
// again at launch. This is a drive policy, not a trust check on the file.
func LocalAppDrive(path string) bool {
	if !filepath.IsAbs(path) {
		return false
	}
	volume := filepath.VolumeName(path)
	if len(volume) != 2 || volume[1] != ':' {
		return false
	}
	root, err := windows.UTF16PtrFromString(volume + "\\")
	if err != nil {
		return false
	}
	switch windows.GetDriveType(root) {
	case windows.DRIVE_FIXED, windows.DRIVE_REMOVABLE, windows.DRIVE_RAMDISK:
		return true
	}
	return false
}

func runSystemButtonAction(action ButtonAction) error {
	if err := action.validate(); err != nil {
		return err
	}
	if action.Kind == "switch_output" {
		return toggleWindowsOutput(strings.TrimSpace(action.OutputA), strings.TrimSpace(action.OutputB))
	}
	if action.Kind == "play_pause" {
		inputs := [2]win.KEYBD_INPUT{
			{Type: win.INPUT_KEYBOARD, Ki: win.KEYBDINPUT{WVk: 0xb3}},
			{Type: win.INPUT_KEYBOARD, Ki: win.KEYBDINPUT{WVk: 0xb3, DwFlags: win.KEYEVENTF_KEYUP}},
		}
		if win.SendInput(2, unsafe.Pointer(&inputs[0]), int32(unsafe.Sizeof(inputs[0]))) != 2 {
			return errors.New("Windows could not send the Play / Pause command")
		}
		return nil
	}
	if action.Kind != "open_app" && action.Kind != "open_url" {
		return errors.New("unsupported button action")
	}

	value := strings.TrimSpace(action.Value)
	target, err := windows.UTF16PtrFromString(value)
	if err != nil {
		return err
	}
	var cwd *uint16
	if action.Kind == "open_app" {
		// Check at press time since drive mappings can change after saving.
		if !LocalAppDrive(value) {
			return errors.New("choose an application on a local drive")
		}
		info, err := os.Stat(value)
		if err != nil || !info.Mode().IsRegular() {
			return errors.New("button application is unavailable")
		}
		cwd, err = windows.UTF16PtrFromString(filepath.Dir(value))
		if err != nil {
			return err
		}
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	err = ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED|ole.COINIT_DISABLE_OLE1DDE)
	var comErr *ole.OleError
	if err != nil && !(errors.As(err, &comErr) && comErr.Code() == 1) {
		return err
	}
	defer ole.CoUninitialize()
	verb, _ := windows.UTF16PtrFromString("open")
	return windows.ShellExecute(0, verb, target, nil, cwd, windows.SW_SHOWNORMAL)
}

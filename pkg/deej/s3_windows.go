package deej

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	hidDLL       = windows.NewLazySystemDLL("hid.dll")
	hidGUID      = hidDLL.NewProc("HidD_GetHidGuid")
	hidGetData   = hidDLL.NewProc("HidD_GetPreparsedData")
	hidFreeData  = hidDLL.NewProc("HidD_FreePreparsedData")
	hidGetCaps   = hidDLL.NewProc("HidP_GetCaps")
	hidGetSerial = hidDLL.NewProc("HidD_GetSerialNumberString")
	cfgmgr       = windows.NewLazySystemDLL("cfgmgr32.dll")
	hidListSize  = cfgmgr.NewProc("CM_Get_Device_Interface_List_SizeW")
	hidList      = cfgmgr.NewProc("CM_Get_Device_Interface_ListW")
)

// HIDP_CAPS is a fixed structure of 32 USHORTs.
type hidCaps struct {
	usage, usagePage                         uint16
	inputLength, outputLength, featureLength uint16
	reserved                                 [27]uint16
}

func s3Paths() ([]string, error) {
	var guid windows.GUID
	hidGUID.Call(uintptr(unsafe.Pointer(&guid)))
	for attempt := 0; attempt < 3; attempt++ {
		var size uint32
		rc, _, _ := hidListSize.Call(uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&guid)), 0, 0)
		if rc != 0 || size == 0 || size > 1<<20 {
			return nil, fmt.Errorf("size HID interface list: result %#x, size %d", rc, size)
		}
		list := make([]uint16, size)
		rc, _, _ = hidList.Call(uintptr(unsafe.Pointer(&guid)), 0, uintptr(unsafe.Pointer(&list[0])), uintptr(size), 0)
		if rc == 0x1a { // CR_BUFFER_SMALL, a device appeared since the size query.
			continue
		}
		if rc != 0 {
			return nil, fmt.Errorf("enumerate HID interfaces: result %#x", rc)
		}
		var paths []string
		start := 0
		for i, ch := range list {
			if ch != 0 {
				continue
			}
			if i == start {
				break
			}
			paths = append(paths, windows.UTF16ToString(list[start:i]))
			start = i + 1
		}
		return paths, nil
	}
	return nil, errors.New("HID interface list changed during discovery")
}

func openHIDPath(path string, access uint32) (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	// Metadata-only probes can coexist. One mixer owns report I/O for the collection.
	var share uint32
	if access == 0 {
		share = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE
	}
	return windows.CreateFile(name, access, share, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED, 0)
}

func s3Identity(handle windows.Handle) string {
	var data uintptr
	result, _, _ := hidGetData.Call(uintptr(handle), uintptr(unsafe.Pointer(&data)))
	if byte(result) == 0 {
		return ""
	}
	defer hidFreeData.Call(data)
	var caps hidCaps
	result, _, _ = hidGetCaps.Call(data, uintptr(unsafe.Pointer(&caps)))
	if uint32(result) != 0x00110000 || caps.usagePage != 0xff48 || caps.usage != 0x44 ||
		caps.inputLength != s3ReportSize || caps.outputLength != s3ReportSize {
		return ""
	}
	var serial [64]uint16
	result, _, _ = hidGetSerial.Call(uintptr(handle), uintptr(unsafe.Pointer(&serial[0])), unsafe.Sizeof(serial))
	if byte(result) == 0 {
		return ""
	}
	id := strings.ToUpper(windows.UTF16ToString(serial[:]))
	if !strings.HasPrefix(id, "DEEJ-") || len(id) != 17 {
		return ""
	}
	for _, digit := range id[5:] {
		if !strings.ContainsRune("0123456789ABCDEF", digit) {
			return ""
		}
	}
	return id
}

func openS3(preferred string) (s3Connection, string, error) {
	paths, err := s3Paths()
	if err != nil {
		return nil, "", err
	}
	var selected, id string
	for _, path := range paths {
		probe, err := openHIDPath(path, 0)
		if err != nil {
			continue
		}
		candidate := s3Identity(probe)
		windows.CloseHandle(probe)
		if candidate == "" || (preferred != "" && preferred != candidate) {
			continue
		}
		if selected != "" {
			return nil, "", errors.New("Multiple Deej S3 controllers found")
		}
		selected, id = path, candidate
	}
	if selected == "" {
		return nil, "", errors.New("Waiting for Deej S3")
	}
	handle, err := openHIDPath(selected, windows.GENERIC_READ|windows.GENERIC_WRITE)
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		return nil, "", errors.New("Deej S3 is in use by another mixer. Quit the other Deej instance to connect")
	}
	if err != nil {
		return nil, "", err
	}
	if s3Identity(handle) != id {
		windows.CloseHandle(handle)
		return nil, "", errors.New("Deej S3 changed during discovery")
	}
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		windows.CloseHandle(handle)
		return nil, "", err
	}
	return &windowsS3{handle: handle, event: event}, id, nil
}

type windowsS3 struct {
	handle, event windows.Handle
}

func (p *windowsS3) close() {
	windows.CloseHandle(p.handle)
	windows.CloseHandle(p.event)
}

func (p *windowsS3) read(buf []byte) (bool, error) {
	return p.transfer(buf, false)
}

func (p *windowsS3) write(buf []byte) error {
	ok, err := p.transfer(buf, true)
	if err == nil && !ok {
		err = errors.New("HID write timed out")
	}
	return err
}

// One owner serializes I/O and drains a cancelled request before releasing
// the event, buffer or OVERLAPPED. A timed-out read is an ordinary idle poll.
func (p *windowsS3) transfer(buf []byte, write bool) (bool, error) {
	if err := windows.ResetEvent(p.event); err != nil {
		return false, err
	}
	overlapped := &windows.Overlapped{HEvent: p.event}
	var done uint32
	var pins runtime.Pinner
	pins.Pin(&buf[0])
	pins.Pin(overlapped)
	pins.Pin(&done)
	defer pins.Unpin()
	var err error
	timeout := uint32(50)
	if write {
		timeout = 200
		err = windows.WriteFile(p.handle, buf, &done, overlapped)
	} else {
		err = windows.ReadFile(p.handle, buf, &done, overlapped)
	}
	if errors.Is(err, windows.ERROR_IO_PENDING) {
		wait, waitErr := windows.WaitForSingleObject(p.event, timeout)
		if waitErr != nil || wait != windows.WAIT_OBJECT_0 {
			windows.CancelIoEx(p.handle, overlapped)
			err = windows.GetOverlappedResult(p.handle, overlapped, &done, true)
			if waitErr != nil {
				return false, waitErr
			}
			if errors.Is(err, windows.ERROR_OPERATION_ABORTED) {
				return false, nil
			}
		} else {
			err = windows.GetOverlappedResult(p.handle, overlapped, &done, false)
		}
	}
	if err != nil {
		return false, err
	}
	if done != uint32(len(buf)) {
		return false, fmt.Errorf("unexpected HID report length: %d", done)
	}
	return true, nil
}

package deej

import (
	"errors"
	"fmt"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"unsafe"

	ole "github.com/go-ole/go-ole"
	wca "github.com/moutend/go-wca"
	"golang.org/x/sys/windows"
)

type AudioOutput struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Available bool   `json:"available"`
}

func ListAudioOutputs() ([]AudioOutput, error) {
	enumerator, cleanup, err := openOutputEnumerator()
	if err != nil {
		return nil, err
	}
	defer cleanup()
	return listAudioOutputs(enumerator)
}

func openOutputEnumerator() (*wca.IMMDeviceEnumerator, func(), error) {
	runtime.LockOSThread()
	err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED|ole.COINIT_DISABLE_OLE1DDE)
	var comErr *ole.OleError
	if err != nil && (!errors.As(err, &comErr) || (comErr.Code() != 1 && comErr.Code() != 0x80010106)) {
		runtime.UnlockOSThread()
		return nil, nil, err
	}
	// RPC_E_CHANGED_MODE means this thread already has a COM apartment.
	initialized := comErr == nil || comErr.Code() == 1
	var enumerator *wca.IMMDeviceEnumerator
	cleanup := func() {
		if enumerator != nil {
			enumerator.Release()
		}
		if initialized {
			ole.CoUninitialize()
		}
		runtime.UnlockOSThread()
	}
	if err := wca.CoCreateInstance(wca.CLSID_MMDeviceEnumerator, 0, wca.CLSCTX_INPROC_SERVER, wca.IID_IMMDeviceEnumerator, &enumerator); err != nil {
		cleanup()
		return nil, nil, err
	}
	return enumerator, cleanup, nil
}

func listAudioOutputs(enumerator *wca.IMMDeviceEnumerator) ([]AudioOutput, error) {
	var collection *wca.IMMDeviceCollection
	if err := enumerator.EnumAudioEndpoints(wca.ERender, wca.DEVICE_STATEMASK_ALL, &collection); err != nil {
		return nil, err
	}
	defer collection.Release()
	var count uint32
	if err := collection.GetCount(&count); err != nil {
		return nil, err
	}
	outputs := make([]AudioOutput, 0, count)
	for index := uint32(0); index < count; index++ {
		var device *wca.IMMDevice
		if err := collection.Item(index, &device); err != nil {
			continue
		}
		var state uint32
		id, idErr := audioEndpointID(device)
		stateErr := device.GetState(&state)
		name, _ := deviceName(device)
		device.Release()
		if idErr != nil || stateErr != nil || id == "" {
			continue
		}
		if name == "" {
			name = id
		}
		outputs = append(outputs, AudioOutput{ID: id, Name: name, Available: state == wca.DEVICE_STATE_ACTIVE})
	}
	sort.Slice(outputs, func(i, j int) bool {
		a, b := outputs[i], outputs[j]
		if a.Available != b.Available {
			return a.Available
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	return outputs, nil
}

// The pinned GetId wrapper stores this pointer in 32 bits. Windows returns
// a pointer-sized LPWSTR allocated with CoTaskMemAlloc.
func audioEndpointID(device *wca.IMMDevice) (string, error) {
	var id *uint16
	result, _, _ := syscall.SyscallN(device.VTable().GetId, uintptr(unsafe.Pointer(device)), uintptr(unsafe.Pointer(&id)))
	if int32(result) < 0 {
		return "", ole.NewError(result)
	}
	if id == nil {
		return "", errors.New("Windows returned an empty audio output identifier")
	}
	defer ole.CoTaskMemFree(uintptr(unsafe.Pointer(id)))
	return windows.UTF16PtrToString(id), nil
}

// IPolicyConfig is used by Windows utilities to change the default audio endpoint.
// The ten methods between IUnknown and SetDefaultEndpoint belong to this IID.
// https://docs.lizardbyte.dev/projects/sunshine/master/PolicyConfig_8h_source.html
var (
	clsidPolicyConfig = ole.NewGUID("{870af99c-171d-4f9e-af0d-e63df40c2bc9}")
	iidPolicyConfig   = ole.NewGUID("{f8679f50-850a-41cf-9c72-430f290290c8}")
)

type policyConfig struct {
	vtable *struct {
		ole.IUnknownVtbl
		_                  [10]uintptr
		setDefaultEndpoint uintptr
	}
}

func (p *policyConfig) setDefault(role uint32, id string) error {
	endpoint, err := windows.UTF16PtrFromString(id)
	if err != nil {
		return err
	}
	result, _, _ := syscall.SyscallN(p.vtable.setDefaultEndpoint, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(endpoint)), uintptr(role))
	if int32(result) < 0 {
		return ole.NewError(result)
	}
	return nil
}

func toggleWindowsOutput(first, second string) error {
	enumerator, cleanup, err := openOutputEnumerator()
	if err != nil {
		return err
	}
	defer cleanup()
	outputs, err := listAudioOutputs(enumerator)
	if err != nil {
		return err
	}
	var policy *policyConfig
	if err := wca.CoCreateInstance(clsidPolicyConfig, 0, wca.CLSCTX_INPROC_SERVER, iidPolicyConfig, &policy); err != nil {
		return fmt.Errorf("open Windows audio output settings: %w", err)
	}
	defer (*ole.IUnknown)(unsafe.Pointer(policy)).Release()

	current := func(role uint32) (string, error) {
		var device *wca.IMMDevice
		if err := enumerator.GetDefaultAudioEndpoint(wca.ERender, role, &device); err != nil {
			return "", err
		}
		defer device.Release()
		return audioEndpointID(device)
	}
	return switchAudioOutput(first, second, outputs, current, policy.setDefault)
}

func switchAudioOutput(first, second string, outputs []AudioOutput, current func(uint32) (string, error), setDefault func(uint32, string) error) error {
	console, err := current(wca.EConsole)
	if err != nil {
		return fmt.Errorf("read the Windows default output: %w", err)
	}
	multimedia, err := current(wca.EMultimedia)
	if err != nil {
		return fmt.Errorf("read the Windows multimedia output: %w", err)
	}
	target := first
	if strings.EqualFold(console, first) {
		target = second
	}
	name := target
	available := false
	for _, output := range outputs {
		if strings.EqualFold(output.ID, target) {
			name, target, available = output.Name, output.ID, output.Available
			break
		}
	}
	if !available {
		return fmt.Errorf("audio output %q is unavailable", name)
	}
	consoleChanged := !strings.EqualFold(console, target)
	if consoleChanged {
		if err := setDefault(wca.EConsole, target); err != nil {
			return fmt.Errorf("switch to %s: %w", name, err)
		}
	}
	if !strings.EqualFold(multimedia, target) {
		if err := setDefault(wca.EMultimedia, target); err != nil {
			switchErr := fmt.Errorf("switch multimedia to %s: %w", name, err)
			if consoleChanged {
				now, readErr := current(wca.EConsole)
				if readErr != nil {
					return errors.Join(switchErr, fmt.Errorf("check output before restoring it: %w", readErr))
				}
				if strings.EqualFold(now, target) {
					if restoreErr := setDefault(wca.EConsole, console); restoreErr != nil {
						return errors.Join(switchErr, fmt.Errorf("restore the previous output: %w", restoreErr))
					}
				}
			}
			return switchErr
		}
	}
	return nil
}

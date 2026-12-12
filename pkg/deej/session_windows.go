package deej

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"unsafe"

	ole "github.com/go-ole/go-ole"

	wca "github.com/moutend/go-wca"
	"go.uber.org/zap"
)

var errNoSuchProcess = errors.New("No such process")
var errRefreshSessions = errors.New("Trigger session refresh")

type wcaSession struct {
	baseSession

	pid         uint32
	processName string

	peak    *endpointPeakMeter
	control *wca.IAudioSessionControl2
	volume  *wca.ISimpleAudioVolume

	eventCtx *ole.GUID
}

type masterSession struct {
	baseSession

	volume *wca.IAudioEndpointVolume
	peak   *endpointPeakMeter

	eventCtx *ole.GUID
}

// The pinned go-wca version exposes the meter IID but omits its interface.
type endpointPeakMeter struct {
	vtable *struct {
		ole.IUnknownVtbl
		getPeakValue uintptr
	}
}

func newWCASession(
	logger *zap.SugaredLogger,
	control *wca.IAudioSessionControl2,
	volume *wca.ISimpleAudioVolume,
	pid uint32,
	processName string,
	eventCtx *ole.GUID,
) (*wcaSession, error) {

	s := &wcaSession{
		control:  control,
		volume:   volume,
		pid:      pid,
		eventCtx: eventCtx,
	}

	// special treatment for system sounds session
	if pid == 0 {
		s.system = true
		s.name = systemSessionName
		s.humanReadableDesc = "system sounds"
	} else {

		s.processName = processName
		s.name = s.processName
		s.humanReadableDesc = fmt.Sprintf("%s (pid %d)", s.processName, s.pid)
	}

	// use a self-identifying session name e.g. deej.sessions.chrome
	s.logger = logger.Named(strings.TrimSuffix(s.Key(), ".exe"))
	s.logger.Debugw(sessionCreationLogMessage, "session", s)

	return s, nil
}

func newMasterSession(
	logger *zap.SugaredLogger,
	volume *wca.IAudioEndpointVolume,
	eventCtx *ole.GUID,
	key string,
	loggerKey string,
) (*masterSession, error) {

	s := &masterSession{
		volume:   volume,
		eventCtx: eventCtx,
	}

	s.logger = logger.Named(loggerKey)
	s.master = true
	s.name = key
	s.humanReadableDesc = key

	s.logger.Debugw(sessionCreationLogMessage, "session", s)

	return s, nil
}

func (s *wcaSession) GetVolume() float32 {
	var level float32

	if err := s.volume.GetMasterVolume(&level); err != nil {
		s.logger.Warnw("Failed to get session volume", "error", err)
	}

	return level
}

func (s *wcaSession) SetVolume(v float32) error {
	if err := s.volume.SetMasterVolume(v, s.eventCtx); err != nil {
		s.logger.Warnw("Failed to set session volume", "error", err)
		return fmt.Errorf("adjust session volume: %w", err)
	}

	s.logger.Debugw("Adjusting session volume", "to", fmt.Sprintf("%.2f", v))

	return nil
}

func (s *wcaSession) ReadVolume() (float32, error) {
	var level float32
	err := s.volume.GetMasterVolume(&level)
	return level, err
}

func (s *wcaSession) ReadMute() (bool, error) {
	// Windows writes a four-byte BOOL through the binding's *bool argument.
	var mute struct {
		value   bool
		padding [3]byte
	}
	err := s.volume.GetMute(&mute.value)
	return mute.value, err
}

func (s *wcaSession) SetMute(mute bool) error {
	return s.volume.SetMute(mute, s.eventCtx)
}

func (s *wcaSession) Release() {
	s.logger.Debug("Releasing audio session")

	if s.peak != nil {
		(*ole.IUnknown)(unsafe.Pointer(s.peak)).Release()
	}
	s.volume.Release()
	s.control.Release()
}

func (s *wcaSession) String() string {
	return fmt.Sprintf(sessionStringFormat, s.humanReadableDesc, s.GetVolume())
}

func (s *masterSession) GetVolume() float32 {
	var level float32

	if err := s.volume.GetMasterVolumeLevelScalar(&level); err != nil {
		s.logger.Warnw("Failed to get session volume", "error", err)
	}

	return level
}

func (s *masterSession) SetVolume(v float32) error {

	if err := s.volume.SetMasterVolumeLevelScalar(v, s.eventCtx); err != nil {
		s.logger.Warnw("Failed to set session volume",
			"error", err,
			"volume", v)

		return fmt.Errorf("adjust session volume: %w", err)
	}

	s.logger.Debugw("Adjusting session volume", "to", fmt.Sprintf("%.2f", v))

	return nil
}

func (s *masterSession) ReadVolume() (float32, error) {
	var level float32
	err := s.volume.GetMasterVolumeLevelScalar(&level)
	return level, err
}

func (s *masterSession) ReadPeak() (float32, error) {
	return readPeak(s.peak)
}
func (s *wcaSession) ReadPeak() (float32, error) { return readPeak(s.peak) }
func readPeak(meter *endpointPeakMeter) (float32, error) {
	if meter == nil {
		return 0, errors.New("peak meter unavailable")
	}
	var peak float32
	hr, _, _ := syscall.SyscallN(meter.vtable.getPeakValue, uintptr(unsafe.Pointer(meter)), uintptr(unsafe.Pointer(&peak)))
	if int32(hr) < 0 {
		return 0, ole.NewError(hr)
	}
	return peak, nil
}

func (s *masterSession) ReadMute() (bool, error) {
	var mute struct {
		value   bool
		padding [3]byte
	}
	err := s.volume.GetMute(&mute.value)
	return mute.value, err
}

func (s *masterSession) SetMute(mute bool) error {
	return s.volume.SetMute(mute, s.eventCtx)
}

func (s *masterSession) Release() {
	s.logger.Debug("Releasing audio session")
	if s.peak != nil {
		(*ole.IUnknown)(unsafe.Pointer(s.peak)).Release()
	}
	s.volume.Release()
}

func (s *masterSession) String() string {
	return fmt.Sprintf(sessionStringFormat, s.humanReadableDesc, s.GetVolume())
}

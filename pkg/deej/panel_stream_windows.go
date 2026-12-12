package deej

import (
	"encoding/hex"
	"encoding/json"
	"time"

	"golang.org/x/sys/windows"
)

// One local, non-blocking, outbound pipe per mixer revision. Only the status
// writer touches the server handle. Audio and HID never wait on the window.
type panelStream struct {
	token     string
	pipe      windows.Handle
	connected bool
}

func streamName(token string) *uint16 {
	name, _ := windows.UTF16PtrFromString(`\\.\pipe\DeejLevels-` + token)
	return name
}

func (s *panelStream) close() {
	if s.pipe != 0 && s.pipe != windows.InvalidHandle {
		windows.CloseHandle(s.pipe)
	}
	*s = panelStream{}
}

type panelFrame struct {
	Positions []float32  `json:"positions"`
	Last      time.Time  `json:"last_frame"`
	Connected bool       `json:"connected"`
	Panel     PanelState `json:"panel"`
}

func (s *panelStream) publish(d *Deej) {
	d.sessions.statusMu.Lock()
	state := d.sessions.status.Panel
	d.sessions.statusMu.Unlock()
	if s.token != state.Token {
		s.close()
		if state.Token == "" {
			return
		}
		pipe, err := windows.CreateNamedPipe(streamName(state.Token), windows.PIPE_ACCESS_OUTBOUND|windows.FILE_FLAG_FIRST_PIPE_INSTANCE, windows.PIPE_TYPE_MESSAGE|windows.PIPE_NOWAIT|windows.PIPE_REJECT_REMOTE_CLIENTS, 1, 8192, 0, 0, nil)
		if err != nil {
			return
		}
		s.token = state.Token
		s.pipe = pipe
	}
	if s.pipe == 0 {
		return
	}
	if !s.connected {
		err := windows.ConnectNamedPipe(s.pipe, nil)
		if err != windows.ERROR_PIPE_CONNECTED {
			if err == windows.ERROR_NO_DATA {
				windows.DisconnectNamedPipe(s.pipe)
			}
			return
		}
		s.connected = true
	}
	serial := d.serial.Status()
	data, err := json.Marshal(panelFrame{serial.Positions, serial.LastFrame, serial.Connected, state})
	if err != nil {
		return
	}
	var n uint32
	if err := windows.WriteFile(s.pipe, data, &n, nil); err != nil || n == 0 {
		windows.DisconnectNamedPipe(s.pipe)
		windows.ConnectNamedPipe(s.pipe, nil)
		s.connected = false
	}
}

// PanelReader is confined to the settings UI thread.
type PanelReader struct{ panelStream }

func (r *PanelReader) Close() { r.close() }

func (r *PanelReader) Latest(token string) json.RawMessage {
	if r.token != token {
		r.close()
		if len(token) != 32 {
			return nil
		}
		if _, err := hex.DecodeString(token); err != nil {
			return nil
		}
		pipe, err := windows.CreateFile(streamName(token), windows.GENERIC_READ|windows.FILE_WRITE_ATTRIBUTES, 0, nil, windows.OPEN_EXISTING, windows.SECURITY_SQOS_PRESENT|windows.SECURITY_ANONYMOUS, 0)
		if err != nil {
			return nil
		}
		mode := uint32(windows.PIPE_READMODE_MESSAGE | windows.PIPE_NOWAIT)
		if windows.SetNamedPipeHandleState(pipe, &mode, nil, nil) != nil {
			windows.CloseHandle(pipe)
			return nil
		}
		r.token, r.pipe = token, pipe
	}
	if r.pipe == 0 {
		return nil
	}
	var latest json.RawMessage
	var buf [4096]byte
	for i := 0; i < 16; i++ {
		var n uint32
		err := windows.ReadFile(r.pipe, buf[:], &n, nil)
		if err == windows.ERROR_NO_DATA {
			break
		}
		if err != nil || n == 0 {
			r.close()
			return nil
		}
		if json.Valid(buf[:n]) {
			latest = append(latest[:0], buf[:n]...)
		}
	}
	return latest
}

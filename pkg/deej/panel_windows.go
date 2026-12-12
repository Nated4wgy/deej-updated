package deej

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"golang.org/x/sys/windows"
)

// Session-local auto-reset events keep the UI out of the COM apartment.
// Rotate the names on every revision so a stale click can't mute a new mapping.
type panelBridge struct {
	events [6]windows.Handle // 0..4 mute, 5 indicates an open front panel
	state  PanelState
	until  time.Time
}

func panelName(token string, id int) *uint16 {
	name, _ := windows.UTF16PtrFromString(fmt.Sprintf("Local\\DeejPanel-%s-%d", token, id))
	return name
}

func SignalPanel(token string, id int) error {
	if _, err := hex.DecodeString(token); err != nil || len(token) != 32 || id < 0 || id > 5 {
		return fmt.Errorf("invalid panel request")
	}
	event, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, panelName(token, id))
	if err != nil {
		return fmt.Errorf("mixer changed, please try again")
	}
	defer windows.CloseHandle(event)
	return windows.SetEvent(event)
}

func (p *panelBridge) close() {
	for _, h := range p.events {
		if h != 0 {
			windows.CloseHandle(h)
		}
	}
	*p = panelBridge{}
}

func (p *panelBridge) reset(m *sessionMap) {
	p.close()
	m.statusMu.Lock()
	m.status.Panel = PanelState{}
	m.statusMu.Unlock()
	var key [16]byte
	rand.Read(key[:])
	p.state.Token = hex.EncodeToString(key[:])
	for i := range p.events {
		h, err := windows.CreateEvent(nil, 0, 0, panelName(p.state.Token, i))
		p.events[i] = h
		if err != nil {
			p.close()
			return
		}
	}
	m.statusMu.Lock()
	m.status.Panel = p.state
	m.statusMu.Unlock()
}

func (p *panelBridge) poll(m *sessionMap) {
	if p.state.Token == "" {
		return
	}
	if r, err := windows.WaitForSingleObject(p.events[5], 0); err == nil && r == windows.WAIT_OBJECT_0 {
		p.until = time.Now().Add(2 * time.Second)
	}
	active := time.Now().Before(p.until)
	changed := false
	for id, old := range p.state.Channels {
		r, err := windows.WaitForSingleObject(p.events[id], 0)
		click := err == nil && r == windows.WAIT_OBJECT_0
		if !active && !click {
			continue
		}
		targets := m.s3Targets(id)
		if click {
			changed = true
			p.state.Error = ""
			if err := toggleMute(targets); err != nil {
				p.state.Error = fmt.Sprintf("Slider %d: %v", id+1, err)
			}
		}
		p.state.Channels[id] = samplePanel(targets, old)
	}
	if !active && !changed {
		return
	}
	if changed && m.config.Controller == s3Controller {
		m.updateS3Feedback()
	}
	m.statusMu.Lock()
	m.status.Panel = p.state
	m.statusMu.Unlock()
}

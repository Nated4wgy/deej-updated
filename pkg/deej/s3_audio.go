package deej

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// s3AudioSession extends volume-only sessions with meter readback and mute for the panel and buttons.
type s3AudioSession interface {
	Session
	ReadVolume() (float32, error)
	ReadMute() (bool, error)
	SetMute(bool) error
}

// S3 audio state is collected on the existing COM worker. USB I/O never
// touches a Core Audio interface.
func (m *sessionMap) s3Targets(id int) []s3AudioSession {
	return m.s3AudioTargets(m.config.SliderMapping[id], id)
}

func (m *sessionMap) s3AudioTargets(mapping []string, slider int) []s3AudioSession {
	var targets []s3AudioSession
	seen := map[string]bool{}
	for _, target := range mapping {
		var keys []string
		if slider >= 0 && strings.EqualFold(target, "deej.current") {
			keys = m.foregroundTargets[slider]
		} else {
			keys = m.resolveTarget(target)
		}
		for _, key := range keys {
			if seen[key] {
				continue
			}
			seen[key] = true
			for _, session := range m.m[key] {
				if target, ok := session.(s3AudioSession); ok {
					targets = append(targets, target)
				}
			}
		}
	}
	return targets
}

func (m *sessionMap) updateS3Feedback() {
	capturedAt := time.Now()
	feedback := emptyS3Feedback()
	feedback.flags = m.config.Display.reportFlags(m.s3View)
	feedback.focus = m.s3Focus
	for id, action := range m.config.Buttons {
		feedback.pages.shortcuts[id] = s3ShortcutLabel(action)
	}
	if m.deej.serial.isS3Connected() {
		if m.s3View == displayMicrophone {
			feedback.pages.micPeak, feedback.pages.micMuted = m.readS3Mic()
		}
		for id := range feedback.volumes {
			mapping := m.config.SliderMapping[id]
			switch len(mapping) {
			case 0:
			case 1:
				label := strings.TrimSuffix(mapping[0], ".exe")
				feedback.labels[id] = strings.TrimPrefix(label, "deej.")
			default:
				feedback.labels[id] = "Group"
			}
			if label := strings.TrimSpace(m.config.Display.Labels[id]); label != "" {
				feedback.labels[id] = label
			}
			targets := m.s3Targets(id)
			if len(targets) == 0 {
				continue
			}
			allMuted, sameVolume := true, true
			var level byte
			for i, session := range targets {
				v, err := session.ReadVolume()
				if err != nil || v < 0 || v > 1 || math.IsNaN(float64(v)) {
					sameVolume = false
				} else {
					pct := byte(v*100 + 0.5)
					if i == 0 {
						level = pct
					} else if pct != level {
						sameVolume = false
					}
				}
				muted, err := session.ReadMute()
				allMuted = allMuted && err == nil && muted
			}
			if sameVolume {
				feedback.volumes[id] = level
			}
			if allMuted {
				feedback.muted |= 1 << id
			}
		}
	}
	m.statusMu.Lock()
	if capturedAt.Before(m.outputUntil) && m.outputToken == m.deej.serial.currentS3Token() {
		feedback.output = m.status.DefaultOutput
	}
	m.lastS3Feedback = capturedAt
	m.s3Feedback = feedback
	m.statusMu.Unlock()
}

func s3ShortcutLabel(action ButtonAction) string {
	switch action.Kind {
	case "mute_slider":
		return "Mute S" + strconv.Itoa(action.Slider+1)
	case "mute_target":
		return "Mute " + strings.TrimSuffix(strings.TrimSpace(action.Value), ".exe")
	case "open_app":
		return "Open " + strings.TrimSuffix(filepath.Base(action.Value), ".exe")
	case "open_url":
		if u, err := url.Parse(strings.TrimSpace(action.Value)); err == nil && u.Hostname() != "" {
			return strings.TrimPrefix(u.Hostname(), "www.")
		}
		return "Open website"
	case "play_pause":
		return "Play / pause"
	case "switch_output":
		return "Swap output"
	case "next_screen":
		return "Next screen"
	default:
		return "Unassigned"
	}
}

func (m *sessionMap) readS3Mic() (byte, bool) {
	for _, session := range m.m["mic"] {
		meter, ok := session.(interface {
			ReadPeak() (float32, error)
			ReadMute() (bool, error)
		})
		if !ok {
			continue
		}
		muted, _ := meter.ReadMute()
		peak, err := meter.ReadPeak()
		if err != nil || peak < 0 || peak > 1 || math.IsNaN(float64(peak)) {
			return s3Unknown, muted
		}
		return byte(peak*100 + 0.5), muted
	}
	return s3Unknown, false
}

func (m *sessionMap) s3DisplayFeedback(connectedAt time.Time) s3Feedback {
	m.statusMu.Lock()
	defer m.statusMu.Unlock()
	if m.lastS3Feedback.Before(connectedAt) {
		return emptyS3Feedback()
	}
	return m.s3Feedback
}

func (m *sessionMap) noteS3Focus(slider int) {
	// Three low bits name a slider (1–5), or zero to dismiss. Upper bits
	// change on every press so repeated actions on one slider remain visible.
	m.s3Focus = ((m.s3Focus & 0xf8) + 8) | byte(slider+1)
}

func (m *sessionMap) handleS3Buttons(presses []buttonPress) {
	if len(presses) == 0 || m.config.Controller != s3Controller {
		return
	}
	for _, press := range presses {
		if !m.buttonPressCurrent(press) {
			continue
		}
		action := m.config.Buttons[press.id]
		var err error
		switch action.Kind {
		case "mute_slider":
			err = toggleMute(m.s3Targets(action.Slider))
			m.noteS3Focus(action.Slider)
		case "mute_target":
			key := strings.TrimSpace(action.Value)
			err = toggleMute(m.s3AudioTargets([]string{key}, -1))
			m.focusS3Target(key)
		case "next_screen":
			pages := displayViewCount
			if !m.deej.serial.Status().DisplayPages {
				pages = displayShortcuts
			}
			if m.s3View >= pages {
				m.s3View = displayMixer
			}
			m.s3View = (m.s3View + 1) % pages
			m.noteS3Focus(-1)
		case "open_app", "open_url", "play_pause", "switch_output":
			select {
			case m.buttonActions <- buttonJob{press: press, action: action}:
				continue
			default:
				err = errors.New("button action queue is busy")
			}
		default:
			continue
		}
		m.setButtonError(err)
	}
	m.updateS3Feedback()
}

func (m *sessionMap) focusS3Target(key string) {
	for id := 0; id < s3Sliders; id++ {
		for _, target := range m.config.SliderMapping[id] {
			if strings.EqualFold(key, target) {
				m.noteS3Focus(id)
				return
			}
		}
	}
}

func toggleMute(targets []s3AudioSession) error {
	if len(targets) == 0 {
		return errors.New("no active audio target for this button")
	}
	allMuted := true
	for _, target := range targets {
		muted, err := target.ReadMute()
		if err != nil {
			return err
		}
		allMuted = allMuted && muted
	}
	var result error
	for _, target := range targets {
		if err := target.SetMute(!allMuted); err != nil {
			result = err
		}
	}
	return result
}

type buttonJob struct {
	press  buttonPress
	action ButtonAction
}

func (m *sessionMap) buttonPressCurrent(press buttonPress) bool {
	return press.token != 0 && press.token == m.deej.serial.currentS3Token() &&
		time.Since(press.received) < time.Second
}

func (m *sessionMap) runButtonActions() {
	for {
		select {
		case <-m.stop:
			return
		case job := <-m.buttonActions:
			if m.buttonPressCurrent(job.press) && m.deej.config.Snapshot().Buttons[job.press.id] == job.action {
				err := runSystemButtonAction(job.action)
				if err != nil {
					err = fmt.Errorf("button %d: %w", job.press.id+1, err)
				}
				m.setButtonError(err)
				if err == nil && job.action.Kind == "switch_output" {
					m.refreshSessions(true)
				}
			}
		}
	}
}

func (m *sessionMap) setButtonError(err error) {
	m.statusMu.Lock()
	defer m.statusMu.Unlock()
	m.status.ButtonError = ""
	if err != nil {
		m.status.ButtonError = err.Error()
		m.logger.Warnw("Button action", "error", err)
	}
}

package deej

import (
	"math"
	"strings"
	"time"
)

type s3AudioSession interface {
	Session
	ReadVolume() (float32, error)
	ReadMute() (bool, error)
	SetMute(bool) error
}

// S3 audio state is collected on the existing COM worker. USB I/O never
// touches a Core Audio interface.
func (m *sessionMap) s3Targets(id int) []s3AudioSession {
	var targets []s3AudioSession
	seen := map[string]bool{}
	for _, target := range m.config.SliderMapping[id] {
		var keys []string
		if strings.EqualFold(target, "deej.current") {
			keys = m.foregroundTargets[id]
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
	if m.deej.serial.isS3Connected() {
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
	m.lastS3Feedback = capturedAt
	m.s3Feedback = feedback
	m.statusMu.Unlock()
}

func (m *sessionMap) s3DisplayFeedback(connectedAt time.Time) s3Feedback {
	m.statusMu.Lock()
	defer m.statusMu.Unlock()
	if m.lastS3Feedback.Before(connectedAt) {
		return emptyS3Feedback()
	}
	return m.s3Feedback
}

func (m *sessionMap) handleS3Buttons(pressed byte) {
	if pressed == 0 || m.config.Controller != s3Controller || !m.deej.serial.isS3Connected() {
		return
	}
	for id := 0; id < s3Buttons; id++ {
		if pressed&(1<<id) == 0 {
			continue
		}
		targets := m.s3Targets(id)
		if len(targets) == 0 {
			continue
		}
		allMuted, readable := true, true
		for _, target := range targets {
			muted, err := target.ReadMute()
			if err != nil {
				m.logger.Warnw("Read mute", "error", err)
				readable = false
				break
			}
			allMuted = allMuted && muted
		}
		if readable {
			for _, target := range targets {
				if err := target.SetMute(!allMuted); err != nil {
					m.logger.Warnw("Set mute", "error", err)
				}
			}
		}
	}
	m.updateS3Feedback()
}

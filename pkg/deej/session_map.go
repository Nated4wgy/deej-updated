package deej

import (
	"fmt"
	"maps"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/omriharel/deej/pkg/deej/util"
	"go.uber.org/zap"
)

const (
	masterSessionName            = "master"
	systemSessionName            = "system"
	inputSessionName             = "mic"
	specialTargetTransformPrefix = "deej."
	specialTargetCurrentWindow   = "current"
	specialTargetAllUnmapped     = "unmapped"
)

type AudioStatus struct {
	Panel           PanelState `json:"panel"`
	DefaultOutput   string     `json:"default_output,omitempty"`
	WindowsLevels   []int      `json:"windows_levels,omitempty"`
	Targets         []string   `json:"targets"`
	Error           string     `json:"error,omitempty"`
	ConfigRevision  string     `json:"config_revision"`
	ConfigError     string     `json:"config_error,omitempty"`
	LastApplyMS     float64    `json:"last_apply_ms"`
	P95ApplyMS      float64    `json:"p95_apply_ms"`
	MaxApplyMS      float64    `json:"max_apply_ms"`
	LastDiscoveryMS float64    `json:"last_discovery_ms"`
	ButtonError     string     `json:"button_error,omitempty"`
}
type sessionMap struct {
	panel                   panelBridge
	foreground              func() ([]string, error)
	foregroundTargets       map[int][]string
	deej                    *Deej
	logger                  *zap.SugaredLogger
	sessionFinder           SessionFinder
	m                       map[string][]Session // accessed only by the audio worker
	desired                 map[int]SliderMoveEvent
	config                  Settings
	configRevision          string
	refresh                 chan bool
	stop                    chan struct{}
	done                    chan struct{}
	stopOnce                sync.Once
	reload                  chan bool
	statusMu                sync.Mutex
	status                  AudioStatus
	samples                 [256]float64
	sampleCount, sampleNext int
	lastRefresh             time.Time
	s3Feedback              s3Feedback
	lastS3Feedback          time.Time
	s3View                  byte
	s3Focus                 byte
	buttonActions           chan buttonJob
	outputUntil             time.Time
	outputToken             uint32
	lastInput               [maxSliders]SliderMoveEvent
	hasInput                [maxSliders]bool
}

func newSessionMap(d *Deej, logger *zap.SugaredLogger, finder SessionFinder) (*sessionMap, error) {
	return &sessionMap{foreground: util.GetCurrentWindowProcessNames, foregroundTargets: map[int][]string{}, deej: d, logger: logger.Named("sessions"), sessionFinder: finder, m: map[string][]Session{}, desired: map[int]SliderMoveEvent{}, buttonActions: make(chan buttonJob, maxPendingButtons), refresh: make(chan bool, 1), stop: make(chan struct{}), done: make(chan struct{}), reload: d.config.SubscribeToChanges()}, nil
}
func (m *sessionMap) Status() AudioStatus {
	m.statusMu.Lock()
	s := m.status
	s.Targets = append([]string(nil), s.Targets...)
	if !m.lastS3Feedback.IsZero() && time.Since(m.lastS3Feedback) < time.Second {
		for _, level := range m.s3Feedback.volumes {
			s.WindowsLevels = append(s.WindowsLevels, int(level))
		}
	}
	samples, n := m.samples, m.sampleCount
	m.statusMu.Unlock()
	// Sort the snapshot off the audio thread and outside its lock.
	if n > 0 {
		sort.Float64s(samples[:n])
		s.P95ApplyMS = samples[(n-1)*95/100]
	}
	return s
}

// Caller holds statusMu. Keep the latest 256 successful movements.
func (m *sessionMap) recordLatency(ms float64) {
	m.samples[m.sampleNext] = ms
	m.sampleNext = (m.sampleNext + 1) % len(m.samples)
	m.sampleCount = min(m.sampleCount+1, len(m.samples))
	m.status.LastApplyMS = ms
}
func (m *sessionMap) initialize() error {
	ready := make(chan error, 1)
	go m.run(ready)
	return <-ready
}
func (m *sessionMap) release() error { m.stopOnce.Do(func() { close(m.stop) }); <-m.done; return nil }
func (m *sessionMap) refreshSessions(force bool) {
	select {
	case m.refresh <- force:
	default:
	}
}
func (m *sessionMap) run(ready chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(m.done)
	if err := initializeAudioThread(); err != nil {
		ready <- err
		return
	}
	defer uninitializeAudioThread()
	defer m.sessionFinder.Release()
	defer m.clear()
	defer m.panel.close()
	m.loadConfig()
	m.discover()
	go m.runButtonActions()
	ready <- nil
	// Discovery is bounded in frequency and never blocks serial ingestion. Core Audio pointers
	// remain on this initialized MTA thread throughout discovery, application and release.
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-m.stop:
			return
		default:
		}
		select {
		case <-m.stop:
			return
		case <-m.reload:
			if m.loadConfig() {
				m.reapply()
			}
			if m.config.Controller == s3Controller {
				m.updateS3Feedback()
			}
		case force := <-m.refresh:
			if force || time.Since(m.lastRefresh) >= time.Second {
				m.discover()
				m.reapply()
			}
		case <-m.deej.serial.pending.notify:
			for _, event := range m.deej.serial.pending.take() {
				m.desired[event.SliderID] = event
				m.apply(event, !event.Snapshot)
			}
			m.handleS3Buttons(m.deej.serial.pending.takeButtons())
		case <-ticker.C:
			m.panel.poll(m)
			if m.config.Controller == s3Controller {
				if time.Since(m.lastS3Feedback) >= 250*time.Millisecond {
					m.updateS3Feedback()
				} else if m.s3View == displayMicrophone && m.deej.serial.isS3Connected() {
					peak, muted := m.readS3Mic()
					m.statusMu.Lock()
					m.s3Feedback.pages.micPeak = peak
					m.s3Feedback.pages.micMuted = muted
					m.statusMu.Unlock()
				}
			}
			changed := false
			if f, ok := m.sessionFinder.(interface{ DevicesChanged() bool }); ok {
				changed = f.DevicesChanged()
			}
			if changed || time.Since(m.lastRefresh) >= 5*time.Second {
				m.discover()
				m.reapply()
			}
		}
	}
}
func (m *sessionMap) loadConfig() bool {
	previous, revision := m.config, m.configRevision
	first := revision == ""
	m.config, m.configRevision, _ = m.deej.config.SnapshotState()
	if first || revision != m.configRevision {
		m.panel.reset(m)
	}
	mappingChanged := !maps.EqualFunc(previous.SliderMapping, m.config.SliderMapping, slices.Equal[[]string])
	sourceChanged := previous.Controller != m.config.Controller || previous.COMPort != m.config.COMPort || previous.BaudRate != m.config.BaudRate
	if sourceChanged {
		for id, event := range m.desired {
			if event.s3Token == 0 || event.s3Token != m.deej.serial.currentS3Token() || m.config.Controller != s3Controller {
				delete(m.desired, id)
			}
		}
	}
	if sourceChanged || previous.InvertSliders != m.config.InvertSliders || !maps.Equal(previous.Calibration, m.config.Calibration) {
		clear(m.hasInput[:])
	}
	if mappingChanged || sourceChanged {
		m.foregroundTargets = map[int][]string{}
	}
	if first || previous.Display.View != m.config.Display.View || previous.Controller != m.config.Controller {
		m.s3View = m.config.Display.initialView()
		m.noteS3Focus(-1)
	}
	if previous.Buttons != m.config.Buttons {
		m.deej.serial.pending.takeButtons()
		m.setButtonError(nil)
	}
	if m.configRevision == "" {
		m.config.SliderMapping = map[int][]string{}
	}
	m.statusMu.Lock()
	m.status.ConfigRevision = m.configRevision
	m.statusMu.Unlock()
	return mappingChanged || sourceChanged || previous.VolumePickup != m.config.VolumePickup || !maps.Equal(previous.Calibration, m.config.Calibration) || previous.InvertSliders != m.config.InvertSliders ||
		previous.NoiseReductionLevel != m.config.NoiseReductionLevel
}
func (m *sessionMap) discover() {
	start := time.Now()
	m.lastRefresh = start
	sessions, err := m.sessionFinder.GetAllSessions()
	if err != nil {
		m.statusMu.Lock()
		m.status.Error = err.Error()
		m.status.LastDiscoveryMS = float64(time.Since(start).Microseconds()) / 1000
		m.statusMu.Unlock()
		m.logger.Warnw("Audio discovery failed; keeping usable targets", "error", err)
		return
	}
	m.clear()
	for _, s := range sessions {
		key := strings.ToLower(s.Key())
		m.m[key] = append(m.m[key], s)
	}
	keys := make([]string, 0, len(m.m))
	for key := range m.m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var output string
	if f, ok := m.sessionFinder.(interface{ DefaultOutput() string }); ok {
		output = f.DefaultOutput()
	}
	token := m.deej.serial.currentS3Token()
	m.statusMu.Lock()
	if output != "" && m.status.DefaultOutput != "" && output != m.status.DefaultOutput && token != 0 {
		m.outputToken = token
		m.outputUntil = time.Now().Add(2 * time.Second)
	}
	m.status.DefaultOutput = output
	m.status.Targets = keys
	m.status.Error = ""
	m.status.LastDiscoveryMS = float64(time.Since(start).Microseconds()) / 1000
	m.statusMu.Unlock()
}
func (m *sessionMap) clear() {
	for _, sessions := range m.m {
		for _, s := range sessions {
			s.Release()
		}
	}
	m.m = map[string][]Session{}
}
func (m *sessionMap) reapply() {
	// A move received during discovery is real input. Cached positions are not.
	var fresh [maxSliders]bool
	for _, event := range m.deej.serial.pending.take() {
		m.desired[event.SliderID] = event
		fresh[event.SliderID] = true
	}
	for id := 0; id < maxSliders; id++ {
		if event, ok := m.desired[id]; ok && (fresh[id] || !m.config.VolumePickup) {
			m.apply(event, fresh[id] && !event.Snapshot)
		}
	}
}
func (m *sessionMap) apply(event SliderMoveEvent, measure bool) {
	id := event.SliderID
	if m.config.Controller == s3Controller {
		if event.s3Token == 0 || event.s3Token != m.deej.serial.currentS3Token() {
			return
		}
		// A reload and a USB report can arrive in either order.
		event.PercentValue = m.config.s3Position(id, event.raw)
	} else if event.s3Token != 0 {
		return
	}
	prev, known := m.lastInput[id], m.hasInput[id]
	m.lastInput[id], m.hasInput[id] = event, true
	if event.Snapshot {
		delete(m.foregroundTargets, id)
	}
	if m.config.VolumePickup && (event.Snapshot || !measure) {
		return
	}
	known = known && prev.s3Token == event.s3Token

	applied := false
	for _, target := range m.config.SliderMapping[event.SliderID] {
		var keys []string
		if strings.EqualFold(target, "deej.current") {
			if event.Snapshot {
				continue
			}
			// Only a real movement may acquire a new foreground target.
			// A reload can clear the binding while retaining a cached position.
			if measure {
				m.foregroundTargets[id] = m.resolveTarget(target)
			}
			keys = m.foregroundTargets[id]
		} else {
			keys = m.resolveTarget(target)
		}
		for _, key := range keys {
			for _, session := range m.m[key] {
				// Read only on real movements with pickup enabled. Sessions in a
				// group can have different levels and pick up independently.
				if m.config.VolumePickup && !canPickUp(session, prev.PercentValue, event.PercentValue, known) {
					continue
				}
				if err := session.SetVolume(event.PercentValue); err != nil {
					m.statusMu.Lock()
					m.status.Error = err.Error()
					m.statusMu.Unlock()
					m.refreshSessions(false)
				} else {
					applied = true
				}
			}
		}
	}
	if measure && applied && !event.ReceivedAt.IsZero() {
		elapsed := float64(time.Since(event.ReceivedAt).Microseconds()) / 1000
		m.statusMu.Lock()
		m.recordLatency(elapsed)
		if elapsed > m.status.MaxApplyMS {
			m.status.MaxApplyMS = elapsed
		}
		m.statusMu.Unlock()
	}
}
func canPickUp(s Session, previous, next float32, known bool) bool {
	var level float32
	if reader, ok := s.(interface{ ReadVolume() (float32, error) }); ok {
		var err error
		level, err = reader.ReadVolume()
		if err != nil {
			return false
		}
	} else {
		level = s.GetVolume()
	}
	// Allow half a percentage point for Windows endpoint rounding.
	const epsilon = 0.0051
	if !known {
		previous = next
	}
	return level >= 0 && level <= 1 && level >= min(previous, next)-epsilon && level <= max(previous, next)+epsilon
}

func (m *sessionMap) resolveTarget(target string) []string {
	target = strings.ToLower(target)
	switch target {
	case "deej.current":
		names, err := m.foreground()
		if err != nil {
			return nil
		}
		keys := make([]string, 0, len(names))
		for _, name := range names {
			key := strings.ToLower(name)
			if key != "" && !slices.Contains(keys, key) {
				keys = append(keys, key)
			}
		}
		return keys
	case "deej.unmapped":
		mapped := map[string]bool{"master": true, "mic": true, "system": true}
		// A foreground fader owns its last binding until movement or reset.
		// Looking up the current window here would retarget stationary faders.
		for _, keys := range m.foregroundTargets {
			for _, key := range keys {
				mapped[key] = true
			}
		}
		for _, targets := range m.config.SliderMapping {
			for _, t := range targets {
				mapped[strings.ToLower(t)] = true
			}
		}
		var keys []string
		for key, sessions := range m.m {
			if mapped[key] {
				continue
			}
			if len(sessions) > 0 {
				if endpoint, ok := sessions[0].(interface{ IsMaster() bool }); ok && endpoint.IsMaster() {
					continue
				}
			}
			keys = append(keys, key)
		}
		sort.Strings(keys)
		return keys
	default:
		return []string{target}
	}
}
func (m *sessionMap) String() string {
	return fmt.Sprintf("<%d audio targets>", len(m.Status().Targets))
}

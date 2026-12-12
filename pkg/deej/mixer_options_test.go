package deej

import (
	"encoding/binary"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestProfilesAndRangesRoundTrip(t *testing.T) {
	s := DefaultSettings()
	s.Controller = s3Controller
	s.Calibration = map[int]FaderRange{2: {74, 950}}
	s.VolumePickup = true
	p := MixerProfile{Name: "Desk", SliderMapping: map[int][]string{0: {"game.exe", "master"}}, Buttons: s.Buttons, Display: s.Display}
	p.Buttons[2] = ButtonAction{Kind: "switch_output", OutputA: "unplugged", OutputB: "speaker-id"}
	p.Display.Labels[4] = "Chat"
	s.Buttons[3] = ButtonAction{Kind: "mute_slider", Slider: 0}
	s.Profiles = []MixerProfile{p}
	filename := filepath.Join(t.TempDir(), "config.yaml")
	if err := SaveSettings(filename, s); err != nil {
		t.Fatal(err)
	}
	got, err := ReadSettings(filename)
	if err != nil || !reflect.DeepEqual(got, s) {
		t.Fatalf("round trip: %+v %v", got, err)
	}
	c := cloneSettings(got)
	c.Profiles[0].SliderMapping[0][0] = "other"
	c.Calibration[2] = FaderRange{0, 1000}
	if !reflect.DeepEqual(got, s) {
		t.Fatal("clone changed saved settings")
	}
	c.Profiles = append(c.Profiles, p)
	c.Profiles[1].Name = "desk"
	if c.Validate() == nil {
		t.Fatal("accepted duplicate profile names")
	}
	c.Profiles = c.Profiles[:1]
	c.Profiles[0].Buttons[0] = ButtonAction{Kind: "open_url", Value: "file:///bad"}
	if c.Validate() == nil {
		t.Fatal("accepted invalid nested button")
	}
	s.Profiles = nil
	s.Calibration = nil
	s.VolumePickup = false
	if err := SaveSettings(filename, s); err != nil {
		t.Fatal(err)
	}
	got, err = ReadSettings(filename)
	if err != nil || len(got.Profiles) != 0 || len(got.Calibration) != 0 || got.VolumePickup {
		t.Fatal("deleted options returned", err)
	}
	if err = RestoreSettingsBackup(filename); err != nil {
		t.Fatal(err)
	}
	got, err = ReadSettings(filename)
	if err != nil || len(got.Profiles) != 1 || got.Profiles[0].Buttons[2] != p.Buttons[2] {
		t.Fatal("restore lost disconnected device", err)
	}
}

func TestPanelScalingAndExtension(t *testing.T) {
	s := DefaultSettings()
	s.Calibration = map[int]FaderRange{1: {100, 900}}
	for raw, want := range map[uint16]float32{0: 0, 100: 0, 104: 0.01, 500: .5, 900: 1, 1000: 1} {
		if v := s.s3Position(1, raw); v != want {
			t.Fatalf("raw %d -> %v", raw, v)
		}
	}
	if s.s3Position(0, 290) != .29 {
		t.Fatal("exact percent lost to floating point")
	}
	s.InvertSliders = true
	if s.s3Position(1, 100) != 1 || s.s3Position(1, 900) != 0 {
		t.Fatal("inversion")
	}
	report := s.panelReport(37, strings.Repeat("A", 40))
	old := s.Display.styleReport(37)
	if string(report[:16]) != string(old[:16]) || report[16] != 1 || report[17] != 1 || binary.LittleEndian.Uint16(report[22:]) != 100 || binary.LittleEndian.Uint16(report[24:]) != 900 || binary.LittleEndian.Uint16(report[36:]) != 1000 || string(report[38:]) != strings.Repeat("A", 26) {
		t.Fatalf("panel packet %x", report)
	}
	for _, r := range []FaderRange{{1, 1001}, {100, 99}, {20, 119}} {
		s.Calibration[0] = r
		if s.Validate() == nil {
			t.Fatal("accepted unsafe range", r)
		}
	}
	input := make([]byte, s3ReportSize)
	input[0], input[1], input[2], input[25] = 1, 1, 37, 7
	binary.LittleEndian.PutUint32(input[29:], 12345)
	binary.LittleEndian.PutUint32(input[33:], 101010)
	decoded, err := decodeS3Input(input, 37)
	if err != nil || !decoded.panelFeedback || decoded.maxSaverUs != 12345 || decoded.minHeapBytes != 101010 {
		t.Fatal("missing extended feedback")
	}
}

type outputFinder struct {
	fakeFinder
	name string
}

func (f *outputFinder) DefaultOutput() string { return f.name }
func pickupFixture(t *testing.T) (*sessionMap, *outputFinder) {
	logger := zap.NewNop().Sugar()
	cfg, _ := NewConfig(logger, nil)
	cfg.current.Controller = s3Controller
	cfg.current.VolumePickup = true
	cfg.revision = "pickup"
	d := &Deej{config: cfg}
	d.serial, _ = NewSerialIO(d, logger)
	d.serial.status = SerialStatus{Connected: true, s3Token: 42}
	finder := &outputFinder{name: "Speakers"}
	m, _ := newSessionMap(d, logger, finder)
	m.loadConfig()
	t.Cleanup(m.clear)
	return m, finder
}
func movement(raw uint16) SliderMoveEvent { return SliderMoveEvent{raw: raw, s3Token: 42} }

func TestPickupSurvivesRefreshAndOutputChanges(t *testing.T) {
	m, f := pickupFixture(t)
	m.discover()
	f.current.value = .64
	snap := movement(100)
	snap.Snapshot = true
	m.apply(snap, false)
	m.apply(movement(400), true)
	if f.current.value != .64 {
		t.Fatal("jumped before reaching current volume")
	}
	m.apply(movement(650), true)
	if f.current.value != .65 {
		t.Fatal("did not pick up on upward crossing")
	}
	f.current.value = .3
	m.desired[0] = movement(650)
	m.reapply()
	m.apply(movement(550), true)
	if f.current.value != .3 {
		t.Fatal("overwrote external change")
	}
	m.deej.serial.pending.publish(movement(290))
	m.reapply()
	if f.current.value != .29 {
		t.Fatal("move during discovery was lost")
	}
	f.name = "Headphones"
	m.discover()
	f.current.value = .81
	m.reapply()
	m.updateS3Feedback()
	if f.current.value != .81 || m.s3Feedback.output != "Headphones" || m.Status().DefaultOutput != "Headphones" {
		t.Fatal("output change", m.s3Feedback.output)
	}
	m.deej.serial.status.s3Token = 43
	m.apply(movement(850), true)
	m.updateS3Feedback()
	if f.current.value != .81 || m.s3Feedback.output != "" {
		t.Fatal("old session leaked into reconnect")
	}
	m.deej.serial.status.s3Token = 42
	m.outputUntil = time.Now().Add(-time.Second)
	m.updateS3Feedback()
	if m.s3Feedback.output != "" {
		t.Fatal("stale output name")
	}
}

type unreadableVolume struct{ fakeSession }

func (*unreadableVolume) ReadVolume() (float32, error) { return 0, errors.New("unavailable") }

func TestPickupIsIndependentPerSession(t *testing.T) {
	m, _ := pickupFixture(t)
	a, b, c := &fakeSession{value: .2}, &fakeSession{value: .7}, &fakeSession{value: .42}
	bad := &unreadableVolume{}
	m.config.SliderMapping[1] = []string{"other"}
	m.m = map[string][]Session{"master": {a, b, bad}, "other": {c}}
	m.apply(movement(50), false)
	m.apply(movement(210), true)
	if a.value != .21 || b.value != .7 || bad.value != 0 || c.value != .42 {
		t.Fatal("changed unrelated session")
	}
	m.apply(movement(740), true)
	if a.value != .74 || b.value != .74 || bad.value != 0 || c.value != .42 {
		t.Fatal("group did not converge")
	}
	m.config.VolumePickup = false
	m.apply(movement(510), false)
	if a.value != .51 || b.value != .51 {
		t.Fatal("default behaviour changed")
	}
}

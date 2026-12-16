package deej

import "testing"

func TestForegroundOwnsSessionUntilRetargeted(t *testing.T) {
	for _, current := range []int{0, 1} {
		for _, pickup := range []bool{false, true} {
			other := 1 - current
			a, b := &panelTestSession{}, &panelTestSession{}
			a.value = .4
			b.value = .7
			focus := "music.exe"
			m := &sessionMap{
				config:            Settings{VolumePickup: pickup, SliderMapping: map[int][]string{current: {"deej.current"}, other: {"deej.unmapped"}}},
				foregroundTargets: map[int][]string{}, foreground: func() ([]string, error) { return []string{focus}, nil },
				m:       map[string][]Session{"music.exe": {a}, "browser.exe": {b}},
				desired: map[int]SliderMoveEvent{current: {SliderID: current, PercentValue: .4}, other: {SliderID: other, PercentValue: .7}},
				deej:    &Deej{serial: &SerialIO{pending: &latestSliders{}}},
			}
			m.apply(m.desired[current], true)
			focus = "browser.exe"
			m.apply(m.desired[other], true)
			m.reapply()
			if got := m.s3Targets(other); len(got) != 1 || got[0] != b || a.value != .4 {
				t.Fatalf("current=%d pickup=%v volume=%v remaining=%d", current, pickup, a.value, len(got))
			}
			m.apply(m.desired[current], true)
			if got := m.s3Targets(other); len(got) != 1 || got[0] != a {
				t.Fatal("old binding still reserved")
			}
			m.apply(SliderMoveEvent{SliderID: current, Snapshot: true}, false)
			if len(m.s3Targets(other)) != 2 {
				t.Fatal("snapshot retained stale binding")
			}
		}
	}
}

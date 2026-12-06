package deej

import (
	"errors"
	"reflect"
	"testing"

	wca "github.com/moutend/go-wca"
)

func TestSwitchAudioOutput(t *testing.T) {
	for _, tc := range []struct {
		name, start, want string
		available, fail   bool
		calls             []uint32
	}{
		{"to headphones", "speakers", "headphones", true, false, []uint32{wca.EConsole, wca.EMultimedia}},
		{"to speakers", "headphones", "speakers", true, false, []uint32{wca.EConsole, wca.EMultimedia}},
		{"from another output", "monitor", "speakers", true, false, []uint32{wca.EConsole, wca.EMultimedia}},
		{"headphones disconnected", "speakers", "speakers", false, false, nil},
		{"restore after multimedia failure", "speakers", "speakers", true, true, []uint32{wca.EConsole, wca.EMultimedia, wca.EConsole}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defaults := map[uint32]string{wca.EConsole: tc.start, wca.EMultimedia: tc.start, wca.ECommunications: "headset"}
			outputs := []AudioOutput{
				{ID: "speakers", Name: "Speakers", Available: true},
				{ID: "headphones", Name: "Headphones", Available: tc.available},
			}
			var calls []uint32
			err := switchAudioOutput("speakers", "headphones", outputs,
				func(role uint32) (string, error) { return defaults[role], nil },
				func(role uint32, id string) error {
					calls = append(calls, role)
					if tc.fail && role == wca.EMultimedia {
						return errors.New("multimedia switch failed")
					}
					defaults[role] = id
					return nil
				})
			if (err != nil) != (!tc.available || tc.fail) {
				t.Fatalf("switch error = %v", err)
			}
			if defaults[wca.EConsole] != tc.want || defaults[wca.EMultimedia] != tc.want || defaults[wca.ECommunications] != "headset" {
				t.Fatalf("unexpected defaults %v", defaults)
			}
			if !reflect.DeepEqual(calls, tc.calls) {
				t.Fatalf("changed roles %v, want %v", calls, tc.calls)
			}
		})
	}
}

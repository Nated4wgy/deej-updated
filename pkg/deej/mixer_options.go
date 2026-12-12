package deej

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// Ranges belong to the physical S3, not to an application profile.
// Endpoints are the original HID readings (0..1000), before inversion.
type FaderRange struct {
	Low  uint16 `json:"low" yaml:"low"`
	High uint16 `json:"high" yaml:"high"`
}

type MixerProfile struct {
	Name          string                  `json:"name" yaml:"name"`
	SliderMapping map[int][]string        `json:"slider_mapping" yaml:"slider_mapping"`
	Display       DisplaySettings         `json:"display" yaml:"display"`
	Buttons       [s3Buttons]ButtonAction `json:"buttons" yaml:"buttons"`
}

func cloneMapping(mapping map[int][]string) map[int][]string {
	out := make(map[int][]string, len(mapping))
	for id, targets := range mapping {
		out[id] = slices.Clone(targets)
	}
	return out
}

func seenKey(mapping *yaml.Node, key string) bool {
	for i := 0; i < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return true
		}
	}
	return false
}

func (s Settings) validateMixerOptions() error {
	for id, r := range s.Calibration {
		if id < 0 || id >= s3Sliders || r.High > 1000 || int(r.High)-int(r.Low) < 100 {
			return fmt.Errorf("slider %d: use endpoints from 0 to 1000 at least 100 apart", id+1)
		}
	}
	if len(s.Profiles) > 32 {
		return fmt.Errorf("keep at most 32 profiles")
	}
	names := map[string]bool{}
	for _, p := range s.Profiles {
		name := strings.ToLower(strings.TrimSpace(p.Name))
		if name == "" || p.Name != strings.TrimSpace(p.Name) || strings.ContainsAny(name, "\n\r\x00") || utf8.RuneCountInString(name) > 40 || names[name] {
			return fmt.Errorf("choose a unique profile name of 1 to 40 characters")
		}
		names[name] = true
		if p.SliderMapping == nil {
			return fmt.Errorf("profile %q needs a slider mapping", p.Name)
		}
		cfg := DefaultSettings()
		cfg.SliderMapping, cfg.Buttons, cfg.Display = p.SliderMapping, p.Buttons, p.Display
		if err := cfg.Validate(); err != nil {
			return fmt.Errorf("profile %q: %w", p.Name, err)
		}
	}
	return nil
}

func (s Settings) faderRange(id int) FaderRange {
	if r, ok := s.Calibration[id]; ok {
		return r
	}
	return FaderRange{High: 1000}
}

func (s Settings) s3Position(id int, raw uint16) float32 {
	r := s.faderRange(id)
	span := int(r.High) - int(r.Low)
	delta := max(0, min(span, int(raw)-int(r.Low)))
	if s.InvertSliders {
		delta = span - delta
	}
	// Round once, identically to the firmware's percentage display.
	return float32((delta*100+span/2)/span) / 100
}

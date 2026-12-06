package deej

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
)

const (
	displayMixer byte = iota
	displayDetail
	displayStatus
	displayViewCount
)

type DisplaySettings struct {
	View         string            `json:"view" yaml:"view"`
	Flip         bool              `json:"flip" yaml:"flip"`
	FocusSeconds uint8             `json:"focus_seconds" yaml:"focus_seconds"`
	Labels       [s3Sliders]string `json:"labels" yaml:"labels"`
}

func (d DisplaySettings) validate() error {
	switch d.View {
	case "", "mixer", "detail", "status":
	default:
		return fmt.Errorf("choose Mixer, Detail or Status for the display")
	}
	if d.FocusSeconds > 7 {
		return fmt.Errorf("display focus duration must be between 0 and 7 seconds")
	}
	for _, label := range d.Labels {
		if len(label) > 40 {
			return fmt.Errorf("display labels must be 10 characters or fewer")
		}
		if len([]rune(label)) > 10 {
			return fmt.Errorf("display labels must be 10 characters or fewer")
		}
	}
	return nil
}

func (d DisplaySettings) initialView() byte {
	switch d.View {
	case "detail":
		return displayDetail
	case "status":
		return displayStatus
	default:
		return displayMixer
	}
}

func (d DisplaySettings) reportFlags(view byte) byte {
	flags := byte(0x80) | view | d.FocusSeconds<<3
	if d.Flip {
		flags |= 1 << 2
	}
	return flags
}

type ButtonAction struct {
	Kind   string `json:"kind" yaml:"kind"`
	Slider int    `json:"slider" yaml:"slider,omitempty"`
	Value  string `json:"value" yaml:"value,omitempty"`
}

func defaultButtonActions() (buttons [s3Buttons]ButtonAction) {
	for id := range buttons {
		buttons[id] = ButtonAction{Kind: "mute_slider", Slider: id}
	}
	return buttons
}

func (a ButtonAction) validate() error {
	value := strings.TrimSpace(a.Value)
	switch a.Kind {
	case "", "none", "play_pause", "next_screen":
	case "mute_slider":
		if a.Slider < 0 || a.Slider >= s3Sliders {
			return fmt.Errorf("choose a slider between 1 and 5")
		}
	case "mute_target":
		if value == "" || len(value) > 260 {
			return fmt.Errorf("choose an audio target")
		}
	case "open_app":
		if len(value) > 1024 || !filepath.IsAbs(value) || !strings.EqualFold(filepath.Ext(value), ".exe") || strings.ContainsAny(value, "\x00\r\n") {
			return fmt.Errorf("choose an absolute path to an .exe file")
		}
	case "open_url":
		u, err := url.Parse(value)
		if len(value) > 2048 || err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
			return fmt.Errorf("enter an http:// or https:// URL")
		}
	default:
		return fmt.Errorf("unknown action %q", a.Kind)
	}
	return nil
}

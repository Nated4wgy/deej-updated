package deej

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	displayMixer byte = iota
	displayDetail
	displayStatus
	displayShortcuts
	displayMicrophone
	displayViewCount
)

type DisplaySettings struct {
	SaverKey     string            `json:"saver_key,omitempty" yaml:"saver_key,omitempty"`
	SaverName    string            `json:"saver_name,omitempty" yaml:"saver_name,omitempty"`
	Theme        DisplayTheme      `json:"theme" yaml:"theme,omitempty"`
	Screensaver  uint16            `json:"screensaver_seconds" yaml:"screensaver_seconds,omitempty"`
	View         string            `json:"view" yaml:"view"`
	Flip         bool              `json:"flip" yaml:"flip"`
	FocusSeconds uint8             `json:"focus_seconds" yaml:"focus_seconds"`
	Labels       [s3Sliders]string `json:"labels" yaml:"labels"`
}

func (d DisplaySettings) validate() error {
	if (d.SaverKey != "" && !validSaverKey(d.SaverKey)) || len(d.SaverName) > 1024 || strings.ContainsAny(d.SaverName, "\x00\n\r") {
		return fmt.Errorf("invalid GIF selection")
	}
	switch d.View {
	case "", "mixer", "detail", "status", "shortcuts", "microphone":
	default:
		return fmt.Errorf("choose a supported display page")
	}
	if d.FocusSeconds > 7 {
		return fmt.Errorf("display focus duration must be between 0 and 7 seconds")
	}
	if d.Screensaver > 600 {
		return fmt.Errorf("screensaver delay must be between 0 and 600 seconds")
	}
	for _, color := range d.Theme.colors() {
		if _, err := rgb565(color); err != nil {
			return err
		}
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
	case "shortcuts":
		return displayShortcuts
	case "microphone":
		return displayMicrophone
	default:
		return displayMixer
	}
}

func (d DisplaySettings) reportFlags(view byte) byte {
	flags := byte(0x80) | (view & 3) | ((view & 4) << 4) | d.FocusSeconds<<3
	if d.Flip {
		flags |= 1 << 2
	}
	return flags
}

type DisplayTheme struct {
	Accent     string `json:"accent" yaml:"accent,omitempty"`
	Background string `json:"background" yaml:"background,omitempty"`
	Text       string `json:"text" yaml:"text,omitempty"`
	Muted      string `json:"muted" yaml:"muted,omitempty"`
}

func (t DisplayTheme) colors() [4]string {
	colors := [4]string{t.Accent, t.Background, t.Text, t.Muted}
	defaults := [4]string{"#FFBF00", "#101018", "#EFEBEF", "#FF5958"}
	for i, color := range colors {
		if color == "" {
			colors[i] = defaults[i]
		}
	}
	return colors
}

func rgb565(color string) (uint16, error) {
	if len(color) == 7 && color[0] == '#' {
		rgb, err := strconv.ParseUint(color[1:], 16, 24)
		if err == nil {
			return uint16((rgb>>8)&0xf800 | (rgb>>5)&0x07e0 | (rgb>>3)&0x1f), nil
		}
	}
	return 0, fmt.Errorf("display colours must use #RRGGBB")
}

type ButtonAction struct {
	Kind    string `json:"kind" yaml:"kind"`
	Slider  int    `json:"slider" yaml:"slider,omitempty"`
	Value   string `json:"value" yaml:"value,omitempty"`
	OutputA string `json:"output_a,omitempty" yaml:"output_a,omitempty"`
	OutputB string `json:"output_b,omitempty" yaml:"output_b,omitempty"`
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
	case "switch_output":
		first, second := strings.TrimSpace(a.OutputA), strings.TrimSpace(a.OutputB)
		if first == "" || second == "" || strings.EqualFold(first, second) {
			return fmt.Errorf("choose two different audio outputs")
		}
		for _, id := range []string{first, second} {
			if len(id) > 1024 || strings.ContainsAny(id, "\x00\r\n") {
				return fmt.Errorf("invalid audio output identifier")
			}
		}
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

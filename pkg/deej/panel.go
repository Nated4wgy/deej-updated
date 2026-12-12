package deej

// The five physical bays use the same target resolution as S3 button presses.
type PanelState struct {
	Token    string          `json:"token,omitempty"`
	Channels [5]PanelChannel `json:"channels"`
	Error    string          `json:"error,omitempty"`
}

type PanelChannel struct {
	Active bool    `json:"active"`
	Muted  bool    `json:"muted"`
	Peak   float32 `json:"peak"`
	Hold   float32 `json:"hold"`
}

func samplePanel(targets []s3AudioSession, previous PanelChannel) PanelChannel {
	c := PanelChannel{Active: len(targets) > 0, Muted: len(targets) > 0}
	for _, session := range targets {
		muted, err := session.ReadMute()
		if err != nil {
			return PanelChannel{}
		}
		if muted {
			continue
		}
		c.Muted = false
		if meter, ok := session.(interface{ ReadPeak() (float32, error) }); ok {
			if peak, err := meter.ReadPeak(); err == nil && peak > c.Peak && peak <= 1 {
				c.Peak = peak
			}
		}
	}
	if c.Active && !c.Muted {
		c.Hold = max(c.Peak, previous.Hold*0.88)
	}
	return c
}

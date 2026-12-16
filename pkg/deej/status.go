package deej

import (
	"encoding/json"
	"os"
	"time"
)

type RuntimeStatus struct {
	UpdatedAt time.Time    `json:"updated_at"`
	Version   string       `json:"version"`
	Serial    SerialStatus `json:"serial"`
	Audio     AudioStatus  `json:"audio"`
}

func (d *Deej) writeStatusLoop() {
	defer close(d.statusDone)
	// Stay inside the three-second freshness window.
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	var stream panelStream
	defer stream.close()
	frames := time.NewTimer(500 * time.Millisecond)
	defer frames.Stop()
	os.MkdirAll("logs", 0755)
	// Only the tray instance owns this file. Clear a snapshot left by a
	// previous forced exit before waiting for the first fresh sample.
	os.Remove("logs/status.json")
	defer os.Remove("logs/status.json")
	for {
		select {
		case <-d.statusStop:
			return
		case <-frames.C:
			stream.publish(d)
			if stream.connected {
				frames.Reset(50 * time.Millisecond)
			} else {
				frames.Reset(500 * time.Millisecond)
			}
		case <-ticker.C:
			audio := d.sessions.Status()
			_, audio.ConfigError = d.config.State()
			status := RuntimeStatus{time.Now(), d.version, d.serial.Status(), audio}
			if data, err := json.Marshal(status); err == nil {
				if err = writeReplacement("logs/status.json", data, false); err != nil {
					d.logger.Debugw("Write status", "error", err)
				}
			}
		}
	}
}

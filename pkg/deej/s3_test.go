package deej

import (
	"encoding/binary"
	"errors"
	"testing"

	"go.uber.org/zap"
)

type s3TestDevice struct {
	t             *testing.T
	token         uint32
	step          int
	s             *SerialIO
	styleReceived bool
	pagesReceived bool
}

func (*s3TestDevice) close() {}

func (p *s3TestDevice) write(report []byte) error {
	p.t.Helper()
	if report[1] == s3PageReport {
		p.pagesReceived = true
		if binary.LittleEndian.Uint32(report[2:6]) != p.token || report[6] != s3Unknown {
			p.t.Fatalf("invalid pages report: %x", report)
		}
		return nil
	}
	if report[1] == 2 {
		p.styleReceived = true
		if binary.LittleEndian.Uint32(report[2:6]) != p.token || binary.LittleEndian.Uint16(report[6:8]) != 0x07e0 || report[14] != 30 {
			p.t.Fatalf("invalid style report: %x", report)
		}
		return nil
	}
	if len(report) != s3ReportSize || report[0] != 2 || report[1] != 1 || report[6] != 255 {
		p.t.Fatalf("invalid initial output report: %x", report)
	}
	p.token = binary.LittleEndian.Uint32(report[2:6])
	if p.token == 0 {
		p.t.Fatal("missing session token")
	}
	return nil
}

func (p *s3TestDevice) read(report []byte) (bool, error) {
	p.t.Helper()
	p.step++
	clear(report)
	report[0], report[1] = 1, 1
	report[25] = 3
	report[26], report[28] = 17, 2
	binary.LittleEndian.PutUint32(report[2:6], p.token)
	binary.LittleEndian.PutUint32(report[6:10], uint32(p.step))
	binary.LittleEndian.PutUint16(report[10:12], 500)
	switch p.step {
	case 1:
		// A queued report from the previous handle must not drive the mixer.
		report[2] ^= 1
	case 2:
		if p.s.Status().Connected || len(p.s.pending.take()) != 0 {
			p.t.Fatal("accepted a report with the wrong session token")
		}
		report[20] = 255
		report[24] = 1
	case 3:
		if !p.styleReceived || !p.s.Status().DisplayStyle {
			p.t.Fatal("display settings were not sent after capability was received")
		}
		status := p.s.Status()
		if !p.pagesReceived || !status.DisplayPages || !status.SaverEnabled || status.SaverActive || status.SaverSeconds != 17 {
			p.t.Fatalf("invalid timer telemetry: %+v", status)
		}
		events := p.s.pending.take()
		if !p.s.Status().Connected || len(events) != 5 || !events[0].Snapshot {
			p.t.Fatalf("expected the first complete report as a snapshot: %+v", events)
		}
		if len(p.s.pending.takeButtons()) != 0 {
			p.t.Fatal("replayed an old button count")
		}
		// The press counter wraps. A single press still toggles once.
		report[20] = 0
		binary.LittleEndian.PutUint16(report[10:12], 800)
	case 4:
		events := p.s.pending.take()
		if len(events) != 1 || events[0].Snapshot || events[0].PercentValue != 0.8 {
			p.t.Fatalf("expected new slider movement: %+v", events)
		}
		if pressed := p.s.pending.takeButtons(); len(pressed) != 1 || pressed[0].id != 0 {
			p.t.Fatal("missed a debounced button press")
		}
		binary.LittleEndian.PutUint32(report[6:10], 3)
		report[20] = 1
		binary.LittleEndian.PutUint16(report[10:12], 700)
	case 5:
		if len(p.s.pending.take()) != 0 || len(p.s.pending.takeButtons()) != 0 {
			p.t.Fatal("processed a repeated sequence number")
		}
		// Two presses between USB reads must survive for actions like Next screen.
		report[20] = 2
	case 6:
		presses := p.s.pending.takeButtons()
		if len(presses) != 2 || presses[0].id != 0 || presses[1].id != 0 ||
			presses[0].token != p.token || p.s.currentS3Token() != p.token {
			p.t.Fatalf("expected two current button presses, got %+v", presses)
		}
		// An impossible jump is ignored and becomes the baseline for the next valid press.
		report[20] = 7
	case 7:
		if len(p.s.pending.takeButtons()) != 0 {
			p.t.Fatal("accepted a five-press jump")
		}
		report[20] = 8
	case 8:
		if got := p.s.pending.takeButtons(); len(got) != 1 || got[0].id != 0 {
			p.t.Fatal("lost valid press after counter jump")
		}
		p.s.Reconnect()
	}
	return true, nil
}

func TestS3DisplayReportUsesReservedBytes(t *testing.T) {
	feedback := emptyS3Feedback()
	feedback.labels[4] = "1234567890"
	display := DisplaySettings{View: "status", Flip: true, FocusSeconds: 3}
	feedback.flags = display.reportFlags(display.initialView())
	feedback.focus = (9 << 3) | 5
	packet := feedback.report(42)
	if packet[1] != 1 || string(packet[52:62]) != feedback.labels[4] ||
		packet[62] != 0x9e || packet[63] != 77 {
		t.Fatalf("invalid display extension: %x", packet[52:])
	}
}

func TestS3ExtraPageLayout(t *testing.T) {
	cfg := DisplaySettings{View: "microphone", Flip: true, FocusSeconds: 2, Screensaver: 75}
	if err := cfg.validate(); err != nil {
		t.Fatal(err)
	}
	if got := cfg.reportFlags(cfg.initialView()); got != 0xd4 {
		t.Fatalf("microphone page flags = %#x", got)
	}
	page := s3PageFeedback{micPeak: 42, micMuted: true}
	page.shortcuts[0] = s3ShortcutLabel(ButtonAction{Kind: "mute_slider", Slider: 4})
	page.shortcuts[3] = "Next screen"
	report := page.report(42)
	if report[6] != 42 || report[7] != 1 || string(report[8:15]) != "Mute S5" ||
		string(report[44:55]) != "Next screen" {
		t.Fatalf("page fields = %x", report[6:])
	}
}

func TestS3RejectsOldReportsAndRebasesButtonCounts(t *testing.T) {
	s := &SerialIO{deej: &Deej{}, logger: zap.NewNop().Sugar(), pending: newLatestSliders(), reconnect: make(chan struct{}, 1)}
	device := &s3TestDevice{t: t, s: s}
	cfg := DefaultSettings()
	cfg.Display.Theme.Accent = "#00ff00"
	cfg.Display.Screensaver = 30
	if err := s.readS3(device, "DEEJ-123456789ABC", cfg); !errors.Is(err, errReconnectRequested) {
		t.Fatalf("expected the pending read to yield to reconnect, got %v", err)
	}
}

package deej

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/omriharel/deej/pkg/deej/util"
)

const (
	s3Controller    = "esp32s3"
	s3Sliders       = 5
	s3Buttons       = 4
	s3ReportSize    = 64
	s3Version       = 1
	s3DisplayReport = 2
	s3PageReport    = 3
	s3ShortcutWidth = 12
	s3Unknown       = 255
	s3Heartbeat     = 250 * time.Millisecond
	s3Stall         = 1500 * time.Millisecond
)

type s3Input struct {
	saver         saverAck
	sequence      uint32
	positions     [s3Sliders]uint16
	presses       [s3Buttons]byte
	held          byte
	displayStyle  bool
	displayPages  bool
	displayFailed bool
	panelFeedback bool
	maxSaverUs    uint32
	minHeapBytes  uint32
	saverSeconds  uint16
	saverFlags    byte
}

type s3Feedback struct {
	output  string
	volumes [s3Sliders]byte
	labels  [s3Sliders]string
	muted   byte
	flags   byte
	focus   byte
	pages   s3PageFeedback
}

type s3PageFeedback struct {
	micPeak   byte
	micMuted  bool
	shortcuts [s3Buttons]string
}

func emptyS3Feedback() s3Feedback {
	return s3Feedback{volumes: [s3Sliders]byte{s3Unknown, s3Unknown, s3Unknown, s3Unknown, s3Unknown}, pages: s3PageFeedback{micPeak: s3Unknown}}
}

func decodeS3Input(report []byte, token uint32) (s3Input, error) {
	var input s3Input
	if len(report) != s3ReportSize || report[0] != 1 || binary.LittleEndian.Uint32(report[2:6]) != token {
		return input, errors.New("unexpected S3 input report")
	}
	if report[1] != s3Version {
		return input, fmt.Errorf("S3 firmware protocol %d, expected %d", report[1], s3Version)
	}
	input.sequence = binary.LittleEndian.Uint32(report[6:10])
	for i := range input.positions {
		value := binary.LittleEndian.Uint16(report[10+2*i:])
		if value > 1000 {
			return s3Input{}, errors.New("S3 slider outside valid range")
		}
		input.positions[i] = value
	}
	copy(input.presses[:], report[20:24])
	if report[24] >= 1<<s3Buttons {
		return s3Input{}, errors.New("invalid S3 button state")
	}
	input.held = report[24]
	input.displayFailed = report[25]&16 != 0
	input.displayStyle = report[25]&1 != 0
	input.panelFeedback = report[25]&4 != 0
	if input.panelFeedback {
		input.maxSaverUs = binary.LittleEndian.Uint32(report[29:33])
		input.minHeapBytes = binary.LittleEndian.Uint32(report[33:37])
	}
	if report[25]&8 != 0 {
		input.saver = saverAck{true, binary.LittleEndian.Uint32(report[37:41]), binary.LittleEndian.Uint16(report[41:43])}
	}
	input.displayPages = report[25]&2 != 0
	if input.displayPages {
		input.saverSeconds = binary.LittleEndian.Uint16(report[26:28])
		input.saverFlags = report[28] & 3
	}
	return input, nil
}

func (f s3Feedback) report(token uint32) [s3ReportSize]byte {
	out := [s3ReportSize]byte{2, s3Version}
	binary.LittleEndian.PutUint32(out[2:6], token)
	copy(out[6:11], f.volumes[:])
	out[11] = f.muted
	out[62], out[63] = f.flags, f.focus
	for i, label := range f.labels {
		writeS3Text(out[12+i*10:12+(i+1)*10], label)
	}
	return out
}

func writeS3Text(dst []byte, label string) {
	for i, r := range []rune(label) {
		if i >= len(dst) {
			break
		}
		if r < 32 || r > 126 {
			r = '?'
		}
		dst[i] = byte(r)
	}
}

func (p s3PageFeedback) report(token uint32) [s3ReportSize]byte {
	out := [s3ReportSize]byte{2, s3PageReport}
	binary.LittleEndian.PutUint32(out[2:6], token)
	out[6] = p.micPeak
	if p.micMuted {
		out[7] = 1
	}
	for i, label := range p.shortcuts {
		writeS3Text(out[8+i*s3ShortcutWidth:8+(i+1)*s3ShortcutWidth], label)
	}
	return out
}

func (d DisplaySettings) styleReport(token uint32) [s3ReportSize]byte {
	report := [s3ReportSize]byte{2, s3DisplayReport}
	binary.LittleEndian.PutUint32(report[2:6], token)
	for i, color := range d.Theme.colors() {
		rgb, _ := rgb565(color) // The configuration has already been validated.
		binary.LittleEndian.PutUint16(report[6+2*i:], rgb)
	}
	binary.LittleEndian.PutUint16(report[14:16], d.Screensaver)
	return report
}

// Reserved bytes in the style packet. Older firmware ignores this extension.
func (cfg Settings) panelReport(token uint32, output string) [s3ReportSize]byte {
	out := cfg.Display.styleReport(token)
	out[16] = 1
	if cfg.InvertSliders {
		out[17] = 1
	}
	for i := 0; i < s3Sliders; i++ {
		r := cfg.faderRange(i)
		binary.LittleEndian.PutUint16(out[18+4*i:], r.Low)
		binary.LittleEndian.PutUint16(out[20+4*i:], r.High)
	}
	writeS3Text(out[38:], output)
	return out
}

type s3Connection interface {
	read([]byte) (bool, error)
	write([]byte) error
	close()
}

func (s *SerialIO) isS3Connected() bool {
	return s.currentS3Token() != 0
}

func (s *SerialIO) currentS3Token() uint32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.suspended.Load() || !s.status.Connected {
		return 0
	}
	return s.status.s3Token
}

func (s *SerialIO) runS3(cfg Settings) error {
	p, id, err := openS3(s.s3ID)
	if err != nil {
		return err
	}
	defer p.close()
	if s.s3ID == "" {
		s.s3ID = id
	}
	return s.readS3(p, id, cfg)
}

func (s *SerialIO) readS3(p s3Connection, id string, cfg Settings) error {
	var nonce [4]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return err
	}
	token := binary.LittleEndian.Uint32(nonce[:])
	if token == 0 {
		token = 1
	}

	var buffer [s3ReportSize]byte
	var last, lastHeartbeat, lastStyle, lastPages, connectedAt time.Time
	var previousStyle, previousFeedback, previousPages [s3ReportSize]byte
	var upload saverUpload
	configPath := userConfigFilepath
	if s.deej.config != nil {
		configPath = s.deej.config.path
	}
	upload.selectFile(configPath, cfg.Display)
	rescale := false
	var previous s3Input
	var lastPositions [s3Sliders]float32
	feedback := emptyS3Feedback()
	opened := time.Now()
	for {
		select {
		case <-s.stop:
			return nil
		case <-s.reconnect:
			return errReconnectRequested
		case <-s.reload:
			next := s.deej.config.Snapshot()
			if next.Controller != cfg.Controller {
				return nil
			}
			rescale = rescale || next.InvertSliders != cfg.InvertSliders || !maps.Equal(cfg.Calibration, next.Calibration) || next.VolumePickup != cfg.VolumePickup
			cfg = next
			upload.selectFile(configPath, cfg.Display)
		default:
		}
		now := time.Now()
		if last.IsZero() && now.Sub(opened) >= s3Stall {
			return errors.New("Deej S3 did not respond to the handshake")
		}
		if !last.IsZero() && now.Sub(last) >= s3Stall {
			return errors.New("Deej S3 stopped sending reports")
		}
		if !last.IsZero() && s.deej.sessions != nil {
			feedback = s.deej.sessions.s3DisplayFeedback(connectedAt)
		}
		if feedback.flags == 0 {
			feedback.flags = cfg.Display.reportFlags(cfg.Display.initialView())
		}
		if !previous.displayPages && (feedback.flags&0x40 != 0 || feedback.flags&3 == displayShortcuts) {
			feedback.flags &^= 0x43 // Older panels fall back to Mixer.
		}
		report := feedback.report(token)
		if now.Sub(lastHeartbeat) >= s3Heartbeat || report != previousFeedback {
			if err := p.write(report[:]); err != nil {
				return fmt.Errorf("write Deej S3 report: %w", err)
			}
			lastHeartbeat, previousFeedback = now, report
		}
		if previous.displayStyle {
			var style [s3ReportSize]byte
			if previous.panelFeedback {
				style = cfg.panelReport(token, feedback.output)
			} else {
				style = cfg.Display.styleReport(token)
			}
			if style != previousStyle || now.Sub(lastStyle) >= 2*time.Second {
				if err := p.write(style[:]); err != nil {
					return fmt.Errorf("write Deej S3 display settings: %w", err)
				}
				lastStyle, previousStyle = now, style
			}
		}
		if previous.displayPages {
			pages := feedback.pages.report(token)
			if pages != previousPages || now.Sub(lastPages) >= 2*time.Second {
				if err := p.write(pages[:]); err != nil {
					return fmt.Errorf("write Deej S3 pages: %w", err)
				}
				lastPages, previousPages = now, pages
			}
		}
		if err := upload.send(p, token, previous.saver, now); err != nil {
			return err
		}
		ok, err := p.read(buffer[:])
		if err != nil {
			return fmt.Errorf("read Deej S3 report: %w", err)
		}
		if !ok {
			continue
		}
		// A wake notification can arrive while a read is pending.
		select {
		case <-s.reconnect:
			return errReconnectRequested
		default:
		}
		input, err := decodeS3Input(buffer[:], token)
		if err != nil || (!last.IsZero() && int32(input.sequence-previous.sequence) <= 0) {
			continue
		}

		first := last.IsZero()
		last = time.Now()
		if first {
			connectedAt = last
			s.logger.Infow("Deej S3 connected", "device", id)
		}
		positions := make([]float32, s3Sliders)
		for i, raw := range input.positions {
			positions[i] = cfg.s3Position(i, raw)
		}
		s.mu.Lock()
		s.status = SerialStatus{Connected: true, Port: "Deej S3", Positions: positions, LastFrame: last,
			RawPositions: input.positions[:], PanelFeedback: input.panelFeedback, DisplayFailed: input.displayFailed,
			CustomSaver: input.saver.enabled, SaverKey: upload.key, SaverPercent: upload.progress(input.saver), SaverError: upload.problem,
			MaxSaverUs: input.maxSaverUs, MinHeapBytes: input.minHeapBytes,
			DeviceID: strings.TrimPrefix(id, "DEEJ-"), Buttons: input.held,
			DisplayStyle: input.displayStyle, DisplayPages: input.displayPages, SaverSeconds: input.saverSeconds,
			SaverActive: input.saverFlags&1 != 0, SaverEnabled: input.saverFlags&2 != 0, s3Token: token}
		s.mu.Unlock()
		for i, value := range positions {
			if first || rescale || util.SignificantlyDifferent(lastPositions[i], value, cfg.NoiseReductionLevel) {
				lastPositions[i] = value
				s.pending.publish(SliderMoveEvent{SliderID: i, PercentValue: value, ReceivedAt: last, Snapshot: first || rescale, raw: input.positions[i], s3Token: token})
			}
		}
		if !first {
			for i, count := range input.presses {
				presses := count - previous.presses[i]
				// Outputs are deliberate actions; discard implausible counter jumps.
				if presses <= 4 {
					for n := byte(0); n < presses; n++ {
						s.pending.publishButton(buttonPress{id: i, token: token, received: last})
					}
				}
			}
		}
		rescale = false
		previous = input
		if first && s.deej.sessions != nil {
			s.deej.sessions.refreshSessions(true)
		}
	}
}

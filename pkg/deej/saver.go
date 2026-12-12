package deej

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Frame format shared by the panel and Windows preview. Palette index zero
// means use the current panel background. Each pixel occupies four bits.
const (
	SaverWidth     = 80
	SaverHeight    = 42
	SaverFrameSize = 2 + 16*2 + SaverWidth*SaverHeight/2
	SaverFrames    = 36
	saverLimit     = SaverFrames * SaverFrameSize
	saverChunk     = 50
)

func validSaverKey(key string) bool {
	if len(key) != 64 {
		return false
	}
	_, err := hex.DecodeString(key)
	return err == nil
}

func checkSaverData(data []byte) error {
	if len(data) == 0 || len(data) > saverLimit || len(data)%SaverFrameSize != 0 || crc32.ChecksumIEEE(data) == 0 {
		return errors.New("invalid GIF frame data")
	}
	for pos := 0; pos < len(data); pos += SaverFrameSize {
		if binary.LittleEndian.Uint16(data[pos:]) < 80 {
			return errors.New("invalid GIF frame delay")
		}
	}
	return nil
}

// Keep profiles and status snapshots small. Only the content hash goes in
// the config. Never interpret a filename supplied by a profile as a path.
func StoreSaver(config string, data []byte) (string, error) {
	if err := checkSaverData(data); err != nil {
		return "", err
	}
	dir := filepath.Join(filepath.Dir(config), "savers")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	key := SettingsRevision(data)
	return key, atomicWrite(filepath.Join(dir, key+".bin"), data)
}

func ReadSaver(config, key string) ([]byte, error) {
	if !validSaverKey(key) {
		return nil, errors.New("invalid screensaver reference")
	}
	f, err := os.Open(filepath.Join(filepath.Dir(config), "savers", key+".bin"))
	if err != nil {
		return nil, errors.New("saved GIF unavailable. Choose the GIF again or restore the savers folder")
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, saverLimit+1))
	if err != nil || SettingsRevision(data) != key || checkSaverData(data) != nil {
		return nil, errors.New("damaged screensaver. Choose the GIF again")
	}
	return data, nil
}

type saverAck struct {
	enabled bool
	id      uint32
	offset  uint16
}

type saverUpload struct {
	key        string
	data       []byte
	id         uint32
	problem    string
	sent       bool
	lastOffset int
	lastSent   time.Time
	retries    int
	restarts   int
}

func (u *saverUpload) selectFile(config string, display DisplaySettings) {
	key := display.SaverKey
	if display.Screensaver == 0 {
		key = ""
	}
	if u.key == key && u.problem == "" {
		return
	}
	*u = saverUpload{key: key}
	if key == "" {
		return
	}
	data, err := ReadSaver(config, key)
	if err != nil {
		u.problem = err.Error()
		return
	}
	u.data = data
	u.id = crc32.ChecksumIEEE(data)
}

func (u *saverUpload) progress(ack saverAck) int {
	if !ack.enabled || u.id == 0 || ack.id != u.id || int(ack.offset) > len(u.data) {
		return 0
	}
	return int(ack.offset) * 100 / len(u.data)
}

// Send one chunk per acknowledgement. Heartbeats, volume and button data
// run normally between chunks. Offset 0 starts a new file or clears it.
func (u *saverUpload) send(p s3Connection, token uint32, ack saverAck, now time.Time) error {
	if !ack.enabled {
		return nil
	}
	pos := 0
	if ack.id == u.id {
		pos = int(ack.offset)
		if pos == len(u.data) {
			return nil
		}
		if pos > len(u.data) || pos%saverChunk != 0 {
			pos = 0
		}
	}
	if u.sent && pos == 0 && u.lastOffset > 0 {
		if u.restarts >= 2 {
			u.problem = "GIF checksum failed. Reconnect the S3 to retry."
			return nil
		}
		u.restarts++
	}
	if u.sent && u.lastOffset == pos {
		if now.Sub(u.lastSent) < 350*time.Millisecond {
			return nil
		}
		if u.retries >= 4 {
			if u.problem == "" {
				u.problem = "GIF upload stalled. Reconnect the S3 to retry."
			}
			return nil
		}
		u.retries++
	} else {
		u.retries = 0
	}
	packet := [s3ReportSize]byte{2, 4}
	binary.LittleEndian.PutUint32(packet[2:], token)
	binary.LittleEndian.PutUint32(packet[6:], u.id)
	binary.LittleEndian.PutUint16(packet[10:], uint16(len(u.data)))
	binary.LittleEndian.PutUint16(packet[12:], uint16(pos))
	copy(packet[14:], u.data[pos:])
	if err := p.write(packet[:]); err != nil {
		return fmt.Errorf("send GIF frame: %w", err)
	}
	u.sent, u.lastOffset, u.lastSent = true, pos, now
	return nil
}

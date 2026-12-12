package deej

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"path/filepath"
	"testing"
	"time"
)

type gifLink struct{ packets [][]byte }

func (p *gifLink) write(b []byte) error    { p.packets = append(p.packets, bytes.Clone(b)); return nil }
func (*gifLink) close()                    {}
func (*gifLink) read([]byte) (bool, error) { return false, nil }

func TestGIFProtocol(t *testing.T) {
	var u saverUpload
	config := filepath.Join(t.TempDir(), "config.yaml")
	data := make([]byte, saverLimit)
	for i := range data {
		data[i] = byte(i)
	}
	for i := 0; i < len(data); i += SaverFrameSize {
		binary.LittleEndian.PutUint16(data[i:], 100)
	}
	key, err := StoreSaver(config, data)
	if err != nil {
		t.Fatal(err)
	}
	display := DisplaySettings{SaverKey: key, Screensaver: 10}
	u.selectFile(config, display)
	p := &gifLink{}
	now := time.Now()
	var ack saverAck
	if err = u.send(p, 3, ack, now); err != nil || len(p.packets) != 0 {
		t.Fatal("sent to older firmware")
	}
	input := make([]byte, s3ReportSize)
	input[0], input[1], input[2], input[25] = 1, 1, 3, 15
	var received []byte
	for len(received) < len(data) {
		d, err := decodeS3Input(input, 3)
		if err != nil {
			t.Fatal(err)
		}
		ack = d.saver
		n := len(p.packets)
		if err = u.send(p, 3, ack, now); err != nil || len(p.packets) != n+1 {
			t.Fatal("upload stalled", n, err)
		}
		b := p.packets[n]
		if len(b) != 64 || b[0] != 2 || b[1] != 4 || binary.LittleEndian.Uint32(b[2:]) != 3 || binary.LittleEndian.Uint32(b[6:]) != crc32.ChecksumIEEE(data) || int(binary.LittleEndian.Uint16(b[10:])) != len(data) || int(binary.LittleEndian.Uint16(b[12:])) != len(received) {
			t.Fatal("bad chunk header")
		}
		if n == 1 {
			u.send(p, 3, ack, now)
			if len(p.packets) != n+1 {
				t.Fatal("duplicate before timeout")
			}
			now = now.Add(time.Second)
			u.send(p, 3, ack, now)
			if len(p.packets) != n+2 || !bytes.Equal(p.packets[n+1], b) {
				t.Fatal("lost chunk not retried")
			}
		}
		received = append(received, b[14:14+min(saverChunk, len(data)-len(received))]...)
		binary.LittleEndian.PutUint32(input[37:], u.id)
		binary.LittleEndian.PutUint16(input[41:], uint16(len(received)))
		now = now.Add(5 * time.Millisecond)
	}
	ack = saverAck{true, u.id, uint16(len(received))}
	n := len(p.packets)
	u.send(p, 3, ack, now)
	if len(p.packets) != n || u.progress(ack) != 100 || !bytes.Equal(received, data) {
		t.Fatal("incomplete upload or continuous traffic")
	}
	u.selectFile(config, DisplaySettings{})
	u.send(p, 3, ack, now)
	if len(p.packets) != n+1 || !bytes.Equal(p.packets[n][6:], make([]byte, 58)) {
		t.Fatal("missing reset")
	}
	u.selectFile(config, display)
	u.send(p, 4, saverAck{enabled: true}, now)
	if len(p.packets) != n+2 || p.packets[n+1][2] != 4 || p.packets[n+1][12] != 0 {
		t.Fatal("reconnect did not restart at zero")
	}
}

func TestMissingGIFAndStall(t *testing.T) {
	if (DisplaySettings{SaverKey: "../test"}).validate() == nil {
		t.Fatal("non-hash accepted")
	}
	var u saverUpload
	u.selectFile(filepath.Join(t.TempDir(), "config.yaml"), DisplaySettings{SaverKey: SettingsRevision(nil), Screensaver: 5})
	if u.problem == "" || u.id != 0 {
		t.Fatal("missing GIF did not fall back")
	}
	u = saverUpload{id: 4, data: make([]byte, SaverFrameSize)}
	p := &gifLink{}
	for i := 0; i < 12; i++ {
		u.send(p, 5, saverAck{enabled: true}, time.Unix(int64(i), 0))
	}
	if len(p.packets) != 5 || u.problem == "" {
		t.Fatal("unbounded retries")
	}
}

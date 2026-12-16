package settingsui

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"testing"

	"github.com/omriharel/deej/pkg/deej"
)

func sampleGIF(t *testing.T, n int) []byte {
	t.Helper()
	p := color.Palette{color.Transparent, color.RGBA{255, 0, 0, 255}, color.RGBA{0, 255, 0, 255}}
	g := gif.GIF{Config: image.Config{ColorModel: p, Width: 80, Height: 42}}
	for i := 0; i < n; i++ {
		rect := image.Rect(0, 0, 80, 42)
		if i == 1 {
			rect = image.Rect(0, 0, 40, 42)
		}
		img := image.NewPaletted(rect, p)
		if i != 2 {
			for j := range img.Pix {
				img.Pix[j] = byte(i%2 + 1)
			}
		}
		g.Image = append(g.Image, img)
		g.Delay = append(g.Delay, 10+i%2*5)
		if i == 1 {
			g.Disposal = append(g.Disposal, gif.DisposalPrevious)
		} else {
			g.Disposal = append(g.Disposal, gif.DisposalNone)
		}
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, &g); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestGIFImport(t *testing.T) {
	folder := t.TempDir()
	config := filepath.Join(folder, "config.yaml")
	source := filepath.Join(folder, "Desk.gif")
	if err := os.WriteFile(source, sampleGIF(t, 3), 0600); err != nil {
		t.Fatal(err)
	}
	result, err := importGIF(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Data) != 3*deej.SaverFrameSize || result.Name != "Desk.gif" {
		t.Fatal("invalid animation metadata")
	}
	at := func(frame, x int) uint16 {
		b := result.Data[frame*deej.SaverFrameSize:]
		index := int(b[34+x/2] >> 4)
		if x%2 == 1 {
			index = int(b[34+x/2] & 15)
		}
		return binary.LittleEndian.Uint16(b[2+index*2:])
	}
	if at(0, 1) != 0xf800 || at(1, 0) != 0x07e0 || at(1, 41) != 0xf800 || at(2, 2) != 0xf800 {
		t.Fatal("palette, partial frame or disposal mismatch")
	}
	if binary.LittleEndian.Uint16(result.Data[deej.SaverFrameSize:]) != 150 {
		t.Fatal("lost GIF timing")
	}
	if err = os.Remove(source); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(folder, "savers")); !os.IsNotExist(err) {
		t.Fatal("preview wrote to disk")
	}
	if _, err := deej.StoreSaver(config, result.Data); err != nil {
		t.Fatal(err)
	}
	data, err := deej.ReadSaver(config, result.Key)
	if err != nil || !bytes.Equal(data, result.Data) {
		t.Fatal("cache requires original GIF", err)
	}
	if err = os.WriteFile(filepath.Join(folder, "savers", result.Key+".bin"), []byte("missing"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = deej.ReadSaver(config, result.Key); err == nil {
		t.Fatal("corrupt file accepted")
	}
}

func TestGIFBounds(t *testing.T) {
	src := sampleGIF(t, 60)
	data, err := convertGIF(src)
	if err != nil || len(data) != deej.SaverFrameSize*36 {
		t.Fatal("sampling failed", err)
	}
	var delay int
	for i := 0; i < len(data); i += deej.SaverFrameSize {
		delay += int(binary.LittleEndian.Uint16(data[i:]))
	}
	if delay != 7500 {
		t.Fatalf("sampled duration %d", delay)
	}
	huge := bytes.Clone(src)
	binary.LittleEndian.PutUint16(huge[6:], 4096)
	for _, bad := range [][]byte{nil, src[:12], src[:len(src)-1], huge, make([]byte, maxSourceBytes+1), sampleGIF(t, 501)} {
		if _, err = convertGIF(bad); err == nil {
			t.Fatal("invalid or oversized GIF accepted")
		}
	}
}
func TestGIFPaletteBounds(t *testing.T) {
	pixels := make([]color.RGBA, 80*42)
	for i := 1; i < len(pixels); i++ {
		pixels[i] = color.RGBA{byte(i), byte(i / 13), byte(255 - i), 255}
	}
	data := make([]byte, deej.SaverFrameSize)
	packPalette(data, pixels)
	if data[34]>>4 != 0 {
		t.Fatal("opaque background")
	}
	for i := 1; i < len(pixels); i++ {
		if data[34+i/2]>>((1-i%2)*4)&15 == 0 {
			t.Fatal("opaque colour became transparent")
		}
	}
}

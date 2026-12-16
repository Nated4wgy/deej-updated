package settingsui

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/omriharel/deej/pkg/deej"
)

const maxSourceBytes = 8 << 20

type importedGIF struct {
	Name string `json:"name"`
	Key  string `json:"key"`
	Data []byte `json:"data"`
}

func importGIF(filename string) (importedGIF, error) {
	var result importedGIF
	f, err := os.Open(filename)
	if err != nil {
		return result, err
	}
	defer f.Close()
	source, err := io.ReadAll(io.LimitReader(f, maxSourceBytes+1))
	if err != nil {
		return result, err
	}
	data, err := convertGIF(source)
	if err != nil {
		return result, err
	}
	// Preview is provisional. Only a validated save may persist this content.
	key := deej.SettingsRevision(data)
	return importedGIF{filepath.Base(filename), key, data}, nil
}

// DecodeAll retains every decoded frame. Bound the descriptors and cumulative
// pixel count before letting the decoder allocate any pixel buffers.
func checkGIF(src []byte) error {
	if len(src) > maxSourceBytes {
		return errors.New("choose a GIF up to 8 MiB")
	}
	invalid := errors.New("choose a valid GIF file")
	config, err := gif.DecodeConfig(bytes.NewReader(src))
	if err != nil || len(src) < 13 || config.Width < 1 || config.Height < 1 {
		return invalid
	}
	if config.Width > 2048 || config.Height > 2048 {
		return errors.New("GIF dimensions must be at most 2048 × 2048")
	}
	tableSize := func(flags byte) int {
		if flags&128 == 0 {
			return 0
		}
		return 6 << uint(flags&7)
	}
	pos := 13 + tableSize(src[10])
	frames, pixels := 0, 0
	for pos < len(src) {
		switch src[pos] {
		case 0x3b:
			if frames == 0 {
				return invalid
			}
			return nil
		case 0x21:
			pos += 2 // extension introducer and label
		case 0x2c:
			if len(src)-pos < 10 {
				return invalid
			}
			w, h := int(binary.LittleEndian.Uint16(src[pos+5:])), int(binary.LittleEndian.Uint16(src[pos+7:]))
			if w < 1 || h < 1 || w > config.Width || h > config.Height {
				return invalid
			}
			pixels += w * h
			frames++
			if frames > 500 || pixels > 48_000_000 {
				return errors.New("choose a shorter or smaller GIF (500 frames and 48 million decoded pixels maximum)")
			}
			pos += 11 + tableSize(src[pos+9]) // descriptor, optional palette and LZW code size
		default:
			return invalid
		}
		for {
			if pos >= len(src) {
				return invalid
			}
			n := int(src[pos])
			pos += 1 + n
			if n == 0 {
				break
			}
		}
	}
	return invalid
}

func convertGIF(src []byte) ([]byte, error) {
	if err := checkGIF(src); err != nil {
		return nil, err
	}
	g, err := gif.DecodeAll(bytes.NewReader(src))
	if err != nil {
		return nil, errors.New("could not decode the GIF frames")
	}
	// Preserve the full timeline when sampling long animations. A zero or
	// one-tick delay is commonly used by GIFs that expect a 100 ms frame.
	total := 0
	for i, ticks := range g.Delay {
		if ticks < 2 {
			ticks = 10
		}
		g.Delay[i] = ticks * 10
		total += g.Delay[i]
		if total > 120000 {
			return nil, errors.New("choose a GIF that loops within two minutes")
		}
	}
	count := min(deej.SaverFrames, len(g.Image), max(1, total/80))
	// Keep variable frame times when they fit the panel's refresh budget.
	exact := count == len(g.Image) && slices.Min(g.Delay) >= 80 && slices.Max(g.Delay) <= 60000
	if !exact {
		count = min(deej.SaverFrames, max(min(2, len(g.Image)), total/80))
	}
	out := make([]byte, count*deej.SaverFrameSize)
	w, h := g.Config.Width, g.Config.Height
	const width, height = deej.SaverWidth, deej.SaverHeight
	dw, dh := width, height
	if w*height > h*width {
		dh = max(1, (width*h+w/2)/w)
	} else {
		dw = max(1, (height*w+h/2)/h)
	}
	// Composite directly at sample positions. This preserves partial-frame GIF
	// updates and transparency without another full-sized image per frame.
	type canvas [width * height]color.RGBA
	var pixels, previous canvas
	end, next := 0, 0
	for i, img := range g.Image {
		previous = pixels
		end += g.Delay[i]
		for y := 0; y < dh; y++ {
			for x := 0; x < dw; x++ {
				sx, sy := (2*x+1)*w/(2*dw), (2*y+1)*h/(2*dh)
				if !image.Pt(sx, sy).In(img.Rect) {
					continue
				}
				index := (y+(height-dh)/2)*width + x + (width-dw)/2
				c := color.RGBAModel.Convert(img.At(sx, sy)).(color.RGBA)
				if c.A != 0 {
					pixels[index] = c
				}
				if g.Disposal[i] == gif.DisposalBackground {
					previous[index] = color.RGBA{}
				}
			}
		}
		for next < count && (exact || next*total/count < end) {
			frame := out[next*deej.SaverFrameSize:][:deej.SaverFrameSize]
			delay := g.Delay[i]
			if !exact {
				delay = (next+1)*total/count - next*total/count
			}
			binary.LittleEndian.PutUint16(frame, uint16(max(80, delay)))
			packPalette(frame, pixels[:])
			next++
			if exact {
				break
			}
		}
		if g.Disposal[i] == gif.DisposalBackground || g.Disposal[i] == gif.DisposalPrevious {
			pixels = previous
		}
	}
	return out, nil
}

// Median cut on a per-frame palette. Reserve index 0 for transparency so a
// background colour change takes effect without converting the GIF again.
func packPalette(frame []byte, pixels []color.RGBA) {
	type rgb [3]int
	var samples []rgb
	for _, c := range pixels {
		if c.A != 0 {
			samples = append(samples, rgb{int(c.R), int(c.G), int(c.B)})
		}
	}
	if len(samples) == 0 {
		return
	}
	boxes := [][]rgb{samples}
	for len(boxes) < 15 {
		which, axis, best := 0, 0, 0
		for i, box := range boxes {
			lo, hi := box[0], box[0]
			for _, c := range box {
				for k := range c {
					lo[k] = min(lo[k], c[k])
					hi[k] = max(hi[k], c[k])
				}
			}
			for k := range lo {
				score := (hi[k] - lo[k]) * (hi[k] - lo[k]) * len(box)
				if score > best {
					best, which, axis = score, i, k
				}
			}
		}
		if best == 0 {
			break
		}
		box := boxes[which]
		slices.SortFunc(box, func(a, b rgb) int { return a[axis] - b[axis] })
		split := len(box) / 2
		for split > 0 && box[split-1][axis] == box[split][axis] {
			split--
		}
		if split == 0 {
			for box[split][axis] == box[0][axis] {
				split++
			}
		}
		boxes[which] = box[:split]
		boxes = append(boxes, box[split:])
	}
	palette := make([]rgb, len(boxes))
	for i, box := range boxes {
		var avg rgb
		for _, c := range box {
			for k := range c {
				avg[k] += c[k]
			}
		}
		for k := range avg {
			avg[k] /= len(box)
		}
		palette[i] = avg
		packed := uint16((avg[0]>>3)<<11 | (avg[1]>>2)<<5 | (avg[2] >> 3))
		binary.LittleEndian.PutUint16(frame[4+i*2:], packed)
	}
	for i, c := range pixels {
		if c.A == 0 {
			continue
		}
		index, best := 0, 1<<30
		for j, p := range palette {
			r, g, b := int(c.R)-p[0], int(c.G)-p[1], int(c.B)-p[2]
			if distance := r*r + g*g + b*b; distance < best {
				index, best = j+1, distance
			}
		}
		if i%2 == 0 {
			index <<= 4
		}
		frame[34+i/2] |= byte(index)
	}
}

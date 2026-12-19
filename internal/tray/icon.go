package tray

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
)

// DefaultIcon returns a 32x32 ICO image of a simple bracket glyph so the tray
// shows something recognisable without shipping a binary asset.
func DefaultIcon() []byte {
	const size = 32
	img := image.NewNRGBA(image.Rect(0, 0, size, size))

	// Transparent background, solid indigo square with a white "H".
	bg := color.NRGBA{R: 0x1e, G: 0x29, B: 0x5c, A: 0xff}
	fg := color.NRGBA{R: 0xf8, G: 0xfa, B: 0xfc, A: 0xff}

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.SetNRGBA(x, y, bg)
		}
	}
	// Draw "H" (two verticals + crossbar) inside the square.
	for y := 8; y < 24; y++ {
		for x := 9; x < 13; x++ {
			img.SetNRGBA(x, y, fg)
		}
		for x := 19; x < 23; x++ {
			img.SetNRGBA(x, y, fg)
		}
	}
	for y := 14; y < 18; y++ {
		for x := 13; x < 19; x++ {
			img.SetNRGBA(x, y, fg)
		}
	}

	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		// png.Encode on an in-memory NRGBA never fails; fall back to empty.
		return nil
	}
	return encodeICO(size, pngBuf.Bytes())
}

// encodeICO wraps a PNG payload in a single-image Windows ICO container.
// Modern shells accept PNG-compressed icon images; this keeps the generator
// tiny and avoids a hand-rolled BMP/AND-mask encoder.
func encodeICO(size int, pngData []byte) []byte {
	// ICONDIR: reserved(2)=0, type(2)=1 (icon), count(2)=1
	// ICONDIRENTRY: 16 bytes
	//   bWidth(1), bHeight(1), bColorCount(1)=0, bReserved(1)=0,
	//   wPlanes(2)=1, dwBytesInRes(4), dwImageOffset(4)
	const iconDirSize = 6
	const entrySize = 16
	offset := iconDirSize + entrySize

	buf := make([]byte, 0, offset+len(pngData))
	buf = binary.LittleEndian.AppendUint16(buf, 0) // reserved
	buf = binary.LittleEndian.AppendUint16(buf, 1) // type = icon
	buf = binary.LittleEndian.AppendUint16(buf, 1) // count

	width := byte(size)
	if size >= 256 {
		width = 0 // ICO convention: 0 means 256
	}
	buf = append(buf, width, width, 0, 0)                    // w, h, colors, reserved
	buf = binary.LittleEndian.AppendUint16(buf, 1)           // planes
	buf = binary.LittleEndian.AppendUint16(buf, 32)          // bitcount
	buf = binary.LittleEndian.AppendUint32(buf, uint32(len(pngData)))
	buf = binary.LittleEndian.AppendUint32(buf, uint32(offset))
	buf = append(buf, pngData...)
	return buf
}

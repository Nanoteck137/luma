package icons

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
)

// EncodeICO builds a Windows .ico containing PNG-compressed entries.
// ICO dimensions are limited to 256x256.
func EncodeICO(images []image.Image) ([]byte, error) {
	if len(images) == 0 {
		return nil, fmt.Errorf("ICO needs at least one image")
	}
	if len(images) > 65535 {
		return nil, fmt.Errorf("too many ICO images")
	}

	encoded := make([][]byte, len(images))
	for i, img := range images {
		b := img.Bounds()
		if b.Dx() > 256 || b.Dy() > 256 {
			return nil, fmt.Errorf("ICO image %d is %dx%d (max 256x256)", i, b.Dx(), b.Dy())
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return nil, fmt.Errorf("encoding ICO image %d: %w", i, err)
		}
		encoded[i] = buf.Bytes()
	}

	var out bytes.Buffer
	write := func(v any) {
		_ = binary.Write(&out, binary.LittleEndian, v)
	}
	write(uint16(0)) // reserved
	write(uint16(1)) // icon type
	write(uint16(len(images)))

	offset := 6 + 16*len(images)
	for i, data := range encoded {
		b := images[i].Bounds()
		w, h := b.Dx(), b.Dy()
		var wb, hb byte
		if w < 256 {
			wb = byte(w)
		}
		if h < 256 {
			hb = byte(h)
		}
		write(wb)
		write(hb)
		write(byte(0))    // palette size
		write(byte(0))    // reserved
		write(uint16(1))  // color planes
		write(uint16(32)) // bits per pixel
		write(uint32(len(data)))
		write(uint32(offset))
		offset += len(data)
	}
	for _, data := range encoded {
		out.Write(data)
	}
	return out.Bytes(), nil
}

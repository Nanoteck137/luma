package icons

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
)

// ICNSImage is one PNG-backed chunk in a .icns file.
type ICNSImage struct {
	Type  string
	Image image.Image
}

// EncodeICNS builds a modern PNG-based Apple .icns file.
func EncodeICNS(images []ICNSImage) ([]byte, error) {
	if len(images) == 0 {
		return nil, fmt.Errorf("ICNS needs at least one image")
	}

	type chunk struct {
		typ  [4]byte
		data []byte
	}
	chunks := make([]chunk, 0, len(images))
	for _, entry := range images {
		if len(entry.Type) != 4 {
			return nil, fmt.Errorf("ICNS chunk type %q must be 4 characters", entry.Type)
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, entry.Image); err != nil {
			return nil, fmt.Errorf("encoding ICNS image %s: %w", entry.Type, err)
		}
		var typ [4]byte
		copy(typ[:], entry.Type)
		chunks = append(chunks, chunk{typ: typ, data: buf.Bytes()})
	}

	total := 8
	for _, c := range chunks {
		total += 8 + len(c.data)
	}

	var out bytes.Buffer
	out.WriteString("icns")
	_ = binary.Write(&out, binary.BigEndian, uint32(total))
	for _, c := range chunks {
		out.Write(c.typ[:])
		_ = binary.Write(&out, binary.BigEndian, uint32(8+len(c.data)))
		out.Write(c.data)
	}
	return out.Bytes(), nil
}

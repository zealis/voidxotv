package content

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestDecodeGalleryImageAcceptsValidPNG(t *testing.T) {
	data := encodeGalleryTestPNG(t, 2, 2)
	mime, ext, width, height, err := decodeGalleryImage(data)
	if err != nil {
		t.Fatalf("valid PNG rejected: %v", err)
	}
	if mime != "image/png" || ext != ".png" || width != 2 || height != 2 {
		t.Fatalf("unexpected metadata: mime=%q ext=%q size=%dx%d", mime, ext, width, height)
	}
}

func TestDecodeGalleryImageRejectsCorruptImage(t *testing.T) {
	data := []byte{0xff, 0xd8, 0xff, 0xe0, 0, 16, 'J', 'F', 'I', 'F', 0}
	if _, _, _, _, err := decodeGalleryImage(data); !errors.Is(err, ErrBadImage) {
		t.Fatalf("expected corrupt image to be rejected, got %v", err)
	}
}

func TestDecodeGalleryImageRejectsOversizedPixelCount(t *testing.T) {
	data := pngIHDRHeader(8001, 5000)
	if _, _, _, _, err := decodeGalleryImage(data); !errors.Is(err, ErrBadImage) {
		t.Fatalf("expected oversized image to be rejected, got %v", err)
	}
}

func encodeGalleryTestPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func pngIHDRHeader(width, height uint32) []byte {
	var buffer bytes.Buffer
	buffer.WriteString("\x89PNG\r\n\x1a\n")
	data := make([]byte, 13)
	binary.BigEndian.PutUint32(data[0:4], width)
	binary.BigEndian.PutUint32(data[4:8], height)
	data[8] = 8
	data[9] = 2
	chunk := append([]byte("IHDR"), data...)
	var size [4]byte
	binary.BigEndian.PutUint32(size[:], uint32(len(data)))
	buffer.Write(size[:])
	buffer.Write(chunk)
	var checksum [4]byte
	binary.BigEndian.PutUint32(checksum[:], crc32.ChecksumIEEE(chunk))
	buffer.Write(checksum[:])
	return buffer.Bytes()
}

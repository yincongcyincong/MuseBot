package utils

import (
	"bytes"
	"fmt"
	"image/png"

	"golang.org/x/image/webp"
)

func WebPToPNG(content []byte) ([]byte, error) {
	if len(content) == 0 {
		return nil, fmt.Errorf("empty webp content")
	}

	img, err := webp.Decode(bytes.NewReader(content))
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

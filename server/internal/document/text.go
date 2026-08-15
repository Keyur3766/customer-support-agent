package document

import (
	"fmt"
	"io"
)

type TextExtractor struct{}

func NewTextExtractor() TextExtractor {
	return TextExtractor{}
}

// Extract returns a .txt file's contents as-is.
func (TextExtractor) Extract(r io.ReaderAt, size int64) (string, error) {
	buf := make([]byte, size)

	if _, err := r.ReadAt(buf, 0); err != nil && err != io.EOF {
		return "", fmt.Errorf("read text file: %w", err)
	}

	return string(buf), nil
}

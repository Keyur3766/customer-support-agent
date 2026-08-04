package document

import (
	"bytes"
	"fmt"
	"io"

	"github.com/ledongthuc/pdf"
)

// Extractor pulls plain text out of an uploaded file. Adding support for a new
// file type means adding an implementation here, not touching the handler.
type Extractor interface {
	Extract(r io.ReaderAt, size int64) (string, error)
}

type PDFExtractor struct{}

func NewPDFExtractor() PDFExtractor {
	return PDFExtractor{}
}

// Extract reads the PDF straight from the reader, so an upload never has to be
// written to disk first.
func (PDFExtractor) Extract(r io.ReaderAt, size int64) (string, error) {
	reader, err := pdf.NewReader(r, size)
	if err != nil {
		return "", fmt.Errorf("open pdf: %w", err)
	}

	plain, err := reader.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("read pdf text: %w", err)
	}

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(plain); err != nil {
		return "", fmt.Errorf("buffer pdf text: %w", err)
	}

	return buf.String(), nil
}

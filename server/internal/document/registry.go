package document

import (
	"errors"
	"io"
	"strings"
)

// ErrUnsupportedFileType is returned when no Extractor is registered for a
// file's extension.
var ErrUnsupportedFileType = errors.New("unsupported file type")

// ExtractorRegistry dispatches extraction to the Extractor registered for a
// file's extension, so callers work with any supported file type through one
// method instead of switching on extension themselves.
type ExtractorRegistry struct {
	extractors map[string]Extractor
}

func NewExtractorRegistry() *ExtractorRegistry {
	return &ExtractorRegistry{
		extractors: map[string]Extractor{
			".pdf":  NewPDFExtractor(),
			".txt":  NewTextExtractor(),
			".docx": NewDocxExtractor(),
		},
	}
}

// Extract looks up the Extractor registered for ext (including the leading
// dot, e.g. ".pdf") and runs it, or returns ErrUnsupportedFileType.
func (r *ExtractorRegistry) Extract(ext string, rd io.ReaderAt, size int64) (string, error) {
	extractor, ok := r.extractors[strings.ToLower(ext)]
	if !ok {
		return "", ErrUnsupportedFileType
	}

	return extractor.Extract(rd, size)
}

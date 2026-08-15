package document

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

type DocxExtractor struct{}

func NewDocxExtractor() DocxExtractor {
	return DocxExtractor{}
}

// Extract pulls the visible text out of a .docx file's word/document.xml
// part. A .docx is a zip archive of XML parts; everything else in it
// (styles, media, headers/footers) is ignored.
func (DocxExtractor) Extract(r io.ReaderAt, size int64) (string, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return "", fmt.Errorf("open docx: %w", err)
	}

	for _, f := range zr.File {
		if f.Name != "word/document.xml" {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			return "", fmt.Errorf("read docx: %w", err)
		}
		defer rc.Close()

		return extractDocxText(rc)
	}

	return "", fmt.Errorf("open docx: word/document.xml not found")
}

// extractDocxText walks the document.xml token stream, collecting the text
// inside <w:t> runs and inserting a newline after each paragraph (<w:p>) so
// the chunker still sees paragraph breaks.
func extractDocxText(r io.Reader) (string, error) {
	decoder := xml.NewDecoder(r)

	var buf strings.Builder
	inText := false

	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("parse docx xml: %w", err)
		}

		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == "t" {
				inText = true
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inText = false
			case "p":
				buf.WriteString("\n")
			}
		case xml.CharData:
			if inText {
				buf.Write(t)
			}
		}
	}

	return buf.String(), nil
}

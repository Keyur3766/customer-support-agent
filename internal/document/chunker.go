// Package document turns uploaded files into the plain-text chunks that get
// embedded. It has no knowledge of HTTP or of any embedding provider.
package document

import "strings"

// Chunker splits text into overlapping windows of words. The overlap keeps
// sentences that straddle a boundary retrievable from either chunk.
type Chunker struct {
	size    int
	overlap int
}

func NewChunker(size, overlap int) Chunker {
	if size <= 0 {
		size = 200
	}
	if overlap < 0 || overlap >= size {
		overlap = size / 4
	}

	return Chunker{size: size, overlap: overlap}
}

func (c Chunker) Chunk(text string) []string {
	words := strings.Fields(text)

	var chunks []string
	for start := 0; start < len(words); {
		end := start + c.size

		if end > len(words) {
			end = len(words)
		}

		chunks = append(chunks, strings.Join(words[start:end], " "))

		if end == len(words) {
			break
		}

		start = end - c.overlap
	}

	return chunks
}

package retrieval

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode"
)

// TextChunk offsets are Go rune indices into the original text. Concatenating
// sourceRunes[start:end] reproduces Text exactly, including whitespace and emoji.
type TextChunk struct {
	Ordinal   int
	Text      string
	StartRune int
	EndRune   int
	Hash      string
}

const (
	chunkTargetTokens = 650
	chunkMaxTokens    = 800
	chunkMinTokens    = 400
	chunkOverlapUnits = 80
)

func runeTokenWeight(r rune) float64 {
	if unicode.IsSpace(r) {
		return 0
	}
	if r < 128 {
		return 0.25
	}
	return 1
}

func tokensBetween(runes []rune, start, end int) float64 {
	u := 0.0
	for i := start; i < end; i++ {
		u += runeTokenWeight(runes[i])
	}
	return u
}

func isChunkBoundary(r rune) bool {
	switch r {
	case '。', '！', '？', '!', '?', '.', '；', ';', '\n':
		return true
	}
	return false
}

func hashChunk(text string) string { s := sha256.Sum256([]byte(text)); return hex.EncodeToString(s[:]) }

// ChunkText creates one retrieval unit for short prompts, or overlapping
// scenario-boundary chunks for long texts. No source text is rewritten.
func ChunkText(text string) []TextChunk {
	runes := []rune(text)
	n := len(runes)
	if n == 0 {
		return nil
	}
	if tokensBetween(runes, 0, n) <= chunkMaxTokens {
		return []TextChunk{{Ordinal: 0, Text: text, StartRune: 0, EndRune: n, Hash: hashChunk(text)}}
	}
	var out []TextChunk
	start := 0
	for start < n {
		units := 0.0
		lastBoundary := -1
		end := n
		for i := start; i < n; i++ {
			if units >= chunkMaxTokens {
				end = i
				break
			}
			r := runes[i]
			units += runeTokenWeight(r)
			if isChunkBoundary(r) && units >= chunkMinTokens {
				lastBoundary = i + 1
			}
		}
		if end == n && lastBoundary > start && tokensBetween(runes, start, lastBoundary) >= chunkMinTokens {
			end = lastBoundary
		}
		if end <= start {
			end = n
		}
		part := string(runes[start:end])
		out = append(out, TextChunk{Ordinal: len(out), Text: part, StartRune: start, EndRune: end, Hash: hashChunk(part)})
		if end >= n {
			break
		}
		// Step back roughly 80 token units for overlap, without moving backwards.
		ns := end - 1
		overlap := 0.0
		for ns > start {
			overlap += runeTokenWeight(runes[ns])
			if overlap >= chunkOverlapUnits {
				break
			}
			ns--
		}
		if ns <= start {
			ns = end
		}
		start = ns
	}
	return out
}

func trimExcerpt(text string, maxRunes int) string {
	r := []rune(text)
	if len(r) <= maxRunes {
		return text
	}
	return strings.TrimSpace(string(r[:maxRunes])) + "…"
}

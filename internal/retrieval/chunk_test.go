package retrieval

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestChunkTextPreservesExactRuneOffsets(t *testing.T) {
	short := "  短提示词，保留空白。🎈 "
	cs := ChunkText(short)
	if len(cs) != 1 || cs[0].StartRune != 0 || cs[0].EndRune != utf8.RuneCountInString(short) || cs[0].Text != short {
		t.Fatalf("short chunk: %+v", cs)
	}
	var b strings.Builder
	paragraph := "这是一个用于压力测试的长段落：先让画面出现变化，再让折叠手持风扇进入镜头。🎬 "
	for i := 0; i < 90; i++ {
		b.WriteString(paragraph)
		if i%5 == 4 {
			b.WriteString("\n")
		}
	}
	text := b.String()
	runes := []rune(text)
	chunks := ChunkText(text)
	if len(chunks) < 2 {
		t.Fatalf("expected multiple chunks, got %d", len(chunks))
	}
	for i, c := range chunks {
		if c.Ordinal != i {
			t.Fatalf("ordinal=%d want %d", c.Ordinal, i)
		}
		if c.StartRune < 0 || c.EndRune > len(runes) || c.StartRune >= c.EndRune {
			t.Fatalf("bad span[%d]=%d,%d n=%d", i, c.StartRune, c.EndRune, len(runes))
		}
		if string(runes[c.StartRune:c.EndRune]) != c.Text {
			t.Fatalf("chunk %d text does not match rune span", i)
		}
		if c.Hash != hashChunk(c.Text) {
			t.Fatalf("chunk %d hash mismatch", i)
		}
		if i > 0 && c.StartRune >= chunks[i-1].EndRune {
			t.Fatalf("missing overlap between %d and %d", i-1, i)
		}
	}
	if chunks[0].StartRune != 0 || chunks[len(chunks)-1].EndRune != len(runes) {
		t.Fatalf("chunks do not cover full text: %d..%d n=%d", chunks[0].StartRune, chunks[len(chunks)-1].EndRune, len(runes))
	}
}

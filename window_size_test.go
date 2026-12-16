package main

import "testing"

func TestWindowSizeForScreenIsAdaptiveFourByThree(t *testing.T) {
	cases := []struct{ sw, sh, w, h int }{
		{1920, 1080, 1200, 900},
		{2560, 1440, 1200, 900},
		{1536, 864, 1064, 798},
		{1366, 768, 960, 720},
		{1024, 768, 960, 720},
	}
	for _, c := range cases {
		w, h := windowSizeForScreen(c.sw, c.sh)
		if w != c.w || h != c.h {
			t.Errorf("screen %dx%d -> %dx%d want %dx%d", c.sw, c.sh, w, h, c.w, c.h)
		}
		if w%4 != 0 || w*3 != h*4 {
			t.Errorf("not exact 4:3: %dx%d", w, h)
		}
	}
}

func TestConstrainWindowRectToFourThree(t *testing.T) {
	tests := []struct {
		name           string
		edge           uintptr
		l, t, r, b     int32
		wl, wt, wr, wb int32
	}{
		{"bottom-right width authoritative", wmszBottomRight, 10, 20, 610, 420, 10, 20, 610, 470},
		{"right edge grows downward", wmszRight, 10, 20, 610, 100, 10, 20, 610, 470},
		{"left edge grows downward from top", wmszLeft, 100, 20, 510, 300, 100, 20, 512, 329},
		{"top-left anchors bottom", wmszTopLeft, 100, 50, 510, 350, 100, 41, 512, 350},
		{"bottom edge keeps top and centres width", wmszBottom, 100, 20, 500, 420, 34, 20, 566, 419},
		{"top edge keeps bottom and centres width", wmszTop, 100, 20, 500, 420, 34, 21, 566, 420},
		{"invalid rect unchanged", wmszRight, 100, 20, 100, 320, 100, 20, 100, 320},
	}
	for _, c := range tests {
		l, tt, r, b := constrainWindowRectToFourThree(c.edge, c.l, c.t, c.r, c.b)
		if l != c.wl || tt != c.wt || r != c.wr || b != c.wb {
			t.Errorf("%s: got %d,%d,%d,%d want %d,%d,%d,%d", c.name, l, tt, r, b, c.wl, c.wt, c.wr, c.wb)
			continue
		}
		w, h := int(r-l), int(b-tt)
		if w > 0 && h > 0 && w*3 != h*4 {
			t.Errorf("%s: result not 4:3: %dx%d", c.name, w, h)
		}
	}
}

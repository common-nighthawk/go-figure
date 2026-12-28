package figure

import (
	"strings"
	"testing"
)

func TestEndmarkInGlyph(t *testing.T) {
	// The first row of ! ends with a literal # followed by the endmark.
	font := "flf2a$ 2 2 4 -1 0\n$#\n$##\n##\n!##\nA#\nB##\n"
	rows := NewFigureWithFont("!\"", strings.NewReader(font), true).Slicify()
	if len(rows) != 2 || rows[0] != "#A" || rows[1] != "!B" {
		t.Fatalf("unexpected rows: %q", rows)
	}
}

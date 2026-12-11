package ui

import "testing"

func glyphFields(g GlyphSet) []string {
	return []string{
		g.Current, g.Village, g.Wild, g.Bare, g.Chest, g.Quest, g.Shrine, g.Boss, g.Unknown,
		g.Cursor, g.Lock, g.Waypoint,
		g.Bullet, g.Heart, g.Spark,
		g.BarFull, g.BarEmpty, g.BarDot,
		g.LinkH, g.LinkV,
		g.ArrowUp, g.ArrowDown, g.ArrowLeft, g.ArrowRight,
		g.Separator,
	}
}

func TestGlyphSets_CompleteAndOrdered(t *testing.T) {
	for _, name := range GlyphOrder {
		g, ok := GlyphSets[name]
		if !ok {
			t.Fatalf("missing glyph set %q", name)
		}
		if g.Name != name {
			t.Fatalf("glyph set %q has name %q", name, g.Name)
		}
		for _, glyph := range glyphFields(g) {
			if glyph == "" {
				t.Fatalf("glyph set %q has an empty field", name)
			}
		}
	}
}

func TestGlyphSets_AsciiIsAscii(t *testing.T) {
	for _, glyph := range glyphFields(GlyphSets["ascii"]) {
		for _, r := range glyph {
			if r > 127 {
				t.Fatalf("ascii set contains non-ASCII glyph %q", glyph)
			}
		}
	}
}

func TestSetGlyphs(t *testing.T) {
	t.Cleanup(func() { _ = SetGlyphs("fancy") })

	if err := SetGlyphs("ascii"); err != nil {
		t.Fatalf("set ascii: %v", err)
	}
	if ActiveGlyphs.Name != "ascii" {
		t.Fatalf("active = %q", ActiveGlyphs.Name)
	}
	if err := SetGlyphs("auto"); err != nil {
		t.Fatalf("set auto: %v", err)
	}
	if ActiveGlyphs.Name != "fancy" {
		t.Fatalf("auto should select fancy, got %q", ActiveGlyphs.Name)
	}
	if err := SetGlyphs("nope"); err == nil {
		t.Fatalf("expected an unknown glyph-set error")
	}
}

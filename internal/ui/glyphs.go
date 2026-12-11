package ui

import "fmt"

// GlyphSet is a terminal symbol repertoire. Fancy uses decorative Unicode,
// mono keeps single-width Unicode, and ascii is the final fallback.
type GlyphSet struct {
	Name string

	Current, Village, Wild, Bare, Chest, Quest, Shrine, Boss, Unknown string
	Cursor, Lock, Waypoint                                            string

	Bullet, Heart, Spark      string
	BarFull, BarEmpty, BarDot string
	LinkH, LinkV              string

	ArrowUp, ArrowDown, ArrowLeft, ArrowRight string
	Separator                                 string
}

// GlyphOrder lists the fallback chain from richest to most portable.
var GlyphOrder = []string{"fancy", "mono", "ascii"}

// GlyphSets holds every repertoire.
var GlyphSets = map[string]GlyphSet{
	"fancy": {
		Name:    "fancy",
		Current: "@", Village: "⌂", Wild: "⚔", Bare: "·", Chest: "▣", Quest: "!", Shrine: "✦", Boss: "☠", Unknown: "?",
		Cursor: "▸", Lock: "⊘", Waypoint: "★",
		Bullet: "•", Heart: "♥", Spark: "⚡",
		BarFull: "█", BarEmpty: "░", BarDot: "●",
		LinkH: "─", LinkV: "│",
		ArrowUp: "↑", ArrowDown: "↓", ArrowLeft: "←", ArrowRight: "→",
		Separator: "·",
	},
	"mono": {
		Name:    "mono",
		Current: "@", Village: "⌂", Wild: "†", Bare: "·", Chest: "◆", Quest: "!", Shrine: "✚", Boss: "☠", Unknown: "?",
		Cursor: "▸", Lock: "⊘", Waypoint: "★",
		Bullet: "•", Heart: "♥", Spark: "⚡",
		BarFull: "█", BarEmpty: "░", BarDot: "●",
		LinkH: "─", LinkV: "│",
		ArrowUp: "↑", ArrowDown: "↓", ArrowLeft: "←", ArrowRight: "→",
		Separator: "·",
	},
	"ascii": {
		Name:    "ascii",
		Current: "@", Village: "H", Wild: "w", Bare: ".", Chest: "$", Quest: "!", Shrine: "+", Boss: "B", Unknown: "?",
		Cursor: ">", Lock: "x", Waypoint: "*",
		Bullet: "*", Heart: "h", Spark: "s",
		BarFull: "#", BarEmpty: "-", BarDot: "o",
		LinkH: "-", LinkV: "|",
		ArrowUp: "^", ArrowDown: "v", ArrowLeft: "<", ArrowRight: ">",
		Separator: "|",
	},
}

// ActiveGlyphs is the repertoire used by the CLI and TUI.
var ActiveGlyphs = GlyphSets["fancy"]

// SetGlyphs selects a repertoire. "auto" means fancy.
func SetGlyphs(name string) error {
	if name == "" || name == "auto" {
		name = "fancy"
	}
	set, ok := GlyphSets[name]
	if !ok {
		return fmt.Errorf("unknown glyph set %q (available: %v)", name, GlyphOrder)
	}
	ActiveGlyphs = set
	return nil
}

// GlyphNames lists the available repertoires.
func GlyphNames() []string {
	return append([]string{}, GlyphOrder...)
}

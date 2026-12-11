package ui

import (
	"fmt"

	"github.com/divijg19/Grimoire/internal/engine"
)

// NodeGlyph returns the active glyph for a map node kind.
func NodeGlyph(kind string) string {
	g := ActiveGlyphs
	switch kind {
	case engine.NodeVillage:
		return g.Village
	case engine.NodeWild:
		return g.Wild
	case engine.NodeChest:
		return g.Chest
	case engine.NodeQuest:
		return g.Quest
	case engine.NodeShrine:
		return g.Shrine
	case engine.NodeBoss:
		return g.Boss
	default:
		return g.Bare
	}
}

// MapLegend is the canonical legend line for the active glyph set.
func MapLegend() string {
	g := ActiveGlyphs
	return fmt.Sprintf("%s you %s home %s wild %s bare %s chest %s quest %s shrine %s boss %s unknown",
		g.Current, g.Village, g.Wild, g.Bare, g.Chest, g.Quest, g.Shrine, g.Boss, g.Unknown)
}

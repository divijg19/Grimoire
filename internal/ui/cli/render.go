package cli

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/divijg19/Grimoire/internal/engine"
	"github.com/divijg19/Grimoire/internal/ui"
)

// ================================
// Color handling
// ================================

var noColor = os.Getenv("NO_COLOR") != ""

type color string

const (
	red     color = "\x1b[31m"
	green   color = "\x1b[32m"
	yellow  color = "\x1b[33m"
	blue    color = "\x1b[34m"
	magenta color = "\x1b[35m"
	cyan    color = "\x1b[36m"
	bold    color = "\x1b[1m"
	dim     color = "\x1b[2m"
	reset   color = "\x1b[0m"
)

func c(s string, clr color) string {
	if noColor {
		return s
	}
	return string(clr) + s + string(reset)
}

// cs applies multiple color/format codes then a single reset.
func cs(s string, clrs ...color) string {
	if noColor {
		return s
	}
	pref := ""
	for _, cl := range clrs {
		pref += string(cl)
	}
	return pref + s + string(reset)
}

// ================================
// Symbols
// ================================

// ================================
// HUD
// ================================

// RenderHUD prints the full character sheet.
func RenderHUD(w io.Writer, state *engine.State) {
	p := state.Player
	width := 64

	hr := "+" + strings.Repeat("-", width-2) + "+"
	title := fmt.Sprintf(" %s (%s) - Lv %d ", p.Name, p.Class, p.Level)
	loc := state.Meta.Location
	if l, ok := engine.Locations[loc]; ok {
		loc = l.Name
	}

	fmt.Fprintln(w, c(hr, cyan))
	leftRaw := padRight(title, max(0, width-2-utf8.RuneCountInString(loc)))
	fmt.Fprintln(w, cs("|"+leftRaw, bold, cyan)+cs(loc+"|", cyan))

	hpBar := bar(p.HP, p.MaxHP, 30)
	hpLine := fmt.Sprintf("| HP %s %s %d/%d", hpBar, ui.ActiveGlyphs.Heart, p.HP, p.MaxHP)
	fmt.Fprintln(w, colorByRatio(hpLine, p.HP, p.MaxHP))

	const spWidth = 12
	filledSP := ui.BarFill(p.SP, p.MaxSP, spWidth)
	spBar := "[" + strings.Repeat(ui.ActiveGlyphs.BarDot, filledSP) + strings.Repeat(" ", spWidth-filledSP) + "]"
	spLine := fmt.Sprintf("| SP %s %s %d/%d", spBar, ui.ActiveGlyphs.Spark, p.SP, p.MaxSP)
	fmt.Fprintln(w, cs(padRight(spLine, width-1)+"|", magenta, bold))

	need := engine.XPToNext(p.Level)
	xpBar := bar(p.XP, need, 30)
	xpLine := fmt.Sprintf("| XP %s %d/%d", xpBar, p.XP, need)
	fmt.Fprintln(w, cs(padRight(xpLine, width-1)+"|", blue, bold))

	res := fmt.Sprintf("| Gold: %d | Commands: %d", p.Gold, state.Meta.CommandCount)
	fmt.Fprintln(w, cs(padRight(res, width-1)+"|", cyan, bold))

	quest, progress, target := engine.ActiveQuest(state)
	qLine := fmt.Sprintf("| Bounty: %s %d/%d", quest.Name, progress, target)
	fmt.Fprintln(w, cs(padRight(qLine, width-1)+"|", magenta))

	if exp := state.Expedition; exp != nil {
		where := exp.Current
		if node := exp.Nodes[exp.Current]; node != nil {
			where = node.Name
		}
		line := fmt.Sprintf("| Expedition: danger %d · %d rooms · %s", exp.Danger, len(exp.Nodes), where)
		fmt.Fprintln(w, cs(padRight(truncateRunes(line, width-1), width-1)+"|", cyan))
	}

	weapon := "none"
	if item, ok := engine.EquippedItem(&p, engine.SlotWeapon); ok {
		weapon = item.Name
	}
	armor := "none"
	if item, ok := engine.EquippedItem(&p, engine.SlotArmor); ok {
		armor = item.Name
	}
	fmt.Fprintln(w, cs(padRight("| Weapon: "+weapon+" | Armor: "+armor, width-1)+"|", cyan))

	fmt.Fprintln(w, cs("| Inventory:", bold, cyan))
	if len(p.Inventory) == 0 {
		fmt.Fprintln(w, c("|  (empty)", dim))
	} else {
		renderInventory(w, p, width)
	}

	fmt.Fprintln(w, c(hr, cyan))
}

// RenderHP prints a compact view showing only the HP line (used after commands).
func RenderHP(w io.Writer, state *engine.State) {
	p := state.Player
	width := 64

	hr := "+" + strings.Repeat("-", width-2) + "+"
	title := fmt.Sprintf(" %s (%s) - Lv %d ", p.Name, p.Class, p.Level)
	loc := state.Meta.Location
	if l, ok := engine.Locations[loc]; ok {
		loc = l.Name
	}

	leftRaw := padRight(title, max(0, width-2-utf8.RuneCountInString(loc)))
	fmt.Fprintln(w, c(hr, cyan))
	fmt.Fprintln(w, cs("|"+leftRaw, bold, cyan)+cs(loc+"|", cyan))

	hpBar := bar(p.HP, p.MaxHP, 30)
	hpLine := fmt.Sprintf("| HP %s %s %d/%d", hpBar, ui.ActiveGlyphs.Heart, p.HP, p.MaxHP)
	fmt.Fprintln(w, colorByRatio(hpLine, p.HP, p.MaxHP))

	fmt.Fprintln(w, c(hr, cyan))
}

// ================================
// Inventory
// ================================

func renderInventory(w io.Writer, p engine.Player, width int) {
	type entry struct {
		id    string
		count int
	}

	items := make([]entry, 0, len(p.Inventory))
	for id, cnt := range p.Inventory {
		items = append(items, entry{id, cnt})
	}

	// keep inventory display deterministic
	sort.Slice(items, func(i, j int) bool { return items[i].id < items[j].id })

	colW := max(1, (width-6)/2)
	for i := 0; i < len(items); i += 2 {
		left := fmt.Sprintf("  - %s x%d", itemName(items[i].id), items[i].count)
		right := ""
		if i+1 < len(items) {
			right = fmt.Sprintf("  - %s x%d", itemName(items[i+1].id), items[i+1].count)
		}
		line := padRight(left, colW) + "  " + padRight(right, colW)
		fmt.Fprintln(w, c("|"+padRight(line, width-2)+"|", dim))
	}
}

// ================================
// Helpers
// ================================

func bar(cur, maxV, w int) string {
	if w <= 0 {
		return "[]"
	}
	if maxV <= 0 {
		return "[" + strings.Repeat(" ", w) + "]"
	}
	filled := ui.BarFill(cur, maxV, w)
	return "[" + strings.Repeat(ui.ActiveGlyphs.BarFull, filled) + strings.Repeat(" ", w-filled) + "]"
}

func colorByRatio(line string, cur, maxV int) string {
	if maxV <= 0 {
		return c(padRight(line, 63)+"|", red)
	}
	ratio := float64(cur) / float64(maxV)
	switch {
	case ratio < 0.4:
		return c(padRight(line, 63)+"|", red)
	case ratio < 0.75:
		return c(padRight(line, 63)+"|", yellow)
	default:
		return c(padRight(line, 63)+"|", green)
	}
}

func padRight(s string, n int) string {
	for utf8.RuneCountInString(s) < n {
		s += " "
	}
	return s
}

func truncateRunes(s string, maxWidth int) string {
	r := []rune(s)
	if len(r) <= maxWidth {
		return s
	}
	return string(r[:maxWidth])
}

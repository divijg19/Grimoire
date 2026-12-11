package tui

import (
	"fmt"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"

	"github.com/divijg19/Grimoire/internal/engine"
	"github.com/divijg19/Grimoire/internal/ui"
)

func renderHUDPanel(state *engine.State, outerWidth int) string {
	p := state.Player
	need := engine.XPToNext(p.Level)
	loc := engine.GetLocation(state.Meta.Location)
	quest, questProgress, questTarget := engine.ActiveQuest(state)

	contentWidth := max(1, outerWidth-styles.SidePanel.GetHorizontalFrameSize())
	lines := []string{
		truncateText(styles.Title.Render(fmt.Sprintf("%s · %s · Lv %d", p.Name, p.Class, p.Level))+" "+styles.Dim.Render(loc.Name), contentWidth),
		truncateText(fmt.Sprintf("HP %d/%d %s", p.HP, p.MaxHP, ratioBar(p.HP, p.MaxHP, 12)), contentWidth),
		truncateText(fmt.Sprintf("SP %d/%d %s", p.SP, p.MaxSP, simpleBar(p.SP, p.MaxSP, 10)), contentWidth),
		truncateText(fmt.Sprintf("XP %d/%d %s", p.XP, need, ratioBar(p.XP, need, 12)), contentWidth),
		truncateText(fmt.Sprintf("Gold %d · Turns %d", p.Gold, state.Meta.CommandCount), contentWidth),
		truncateText(fmt.Sprintf("Bounty %s %d/%d", quest.Name, questProgress, questTarget), contentWidth),
	}
	return styles.SidePanel.Width(outerWidth).Render(strings.Join(lines, "\n"))
}

func (m model) renderPackPanel(outerWidth, contentHeight int) string {
	contentWidth := max(1, outerWidth-styles.InventoryPanel.GetHorizontalFrameSize())
	title := "Pack & Gear"
	if m.focus == focusRail {
		title = "▸ " + title
	}
	lines := []string{styles.Title.Render(title), ""}

	weapon := "none"
	if item, ok := engine.EquippedItem(&m.state.Player, engine.SlotWeapon); ok {
		weapon = item.Name
	}
	armor := "none"
	if item, ok := engine.EquippedItem(&m.state.Player, engine.SlotArmor); ok {
		armor = item.Name
	}
	lines = append(lines,
		truncateText(styles.Dim.Render("Weapon: ")+weapon, contentWidth),
		truncateText(styles.Dim.Render("Armor:  ")+armor, contentWidth),
		"",
	)

	ids := m.packItemIDs()
	if len(ids) == 0 {
		lines = append(lines, styles.Dim.Render("(empty)"))
		return styles.InventoryPanel.Width(outerWidth).Height(max(1, contentHeight)).Render(strings.Join(lines, "\n"))
	}

	rows := max(1, contentHeight-len(lines)-1)
	cursor := min(max(m.packCursor, 0), len(ids)-1)
	offset := m.packOffset
	if cursor < offset {
		offset = cursor
	}
	if cursor >= offset+rows {
		offset = cursor - rows + 1
	}

	for i := offset; i < len(ids) && i < offset+rows; i++ {
		id := ids[i]
		marker := "  "
		if i == cursor {
			marker = "▸ "
		}
		row := truncateText(fmt.Sprintf("%s%s x%d", marker, itemDisplayName(id), m.state.Player.Inventory[id]), contentWidth)
		if i == cursor && m.focus == focusRail {
			row = styles.SelectedRow.Render(padRightDisplay(row, contentWidth))
		}
		lines = append(lines, row)
	}

	panel := styles.InventoryPanel
	if m.focus == focusRail {
		panel = panel.BorderForeground(lipgloss.Color(styles.Focus))
	}
	return panel.Width(outerWidth).Height(max(1, contentHeight)).Render(strings.Join(lines, "\n"))
}

func renderInputPanel(outerWidth int, inputValue string, focused bool) string {
	contentWidth := max(1, outerWidth-styles.InputPanel.GetHorizontalFrameSize())
	promptPrefix := "❯ "
	prefixWidth := lipgloss.Width(promptPrefix)
	cleanValue := strings.ReplaceAll(strings.ReplaceAll(inputValue, "\n", " "), "\r", " ")
	inputTextWidth := max(1, contentWidth-prefixWidth)
	inputText := truncateText(cleanValue, inputTextWidth)
	inputLine := styles.Prompt.Render(promptPrefix) + inputText
	if strings.TrimSpace(cleanValue) == "" {
		inputLine = styles.Prompt.Render(promptPrefix) + styles.Dim.Render(truncateText(promptPlaceholder, inputTextWidth))
	}
	panel := styles.InputPanel
	if focused {
		panel = panel.BorderForeground(lipgloss.Color(styles.Focus))
	}
	return panel.Width(outerWidth).Height(promptContentHeight).Render(inputLine)
}

func renderFooter(width int) string {
	if width <= 0 {
		return ""
	}
	return styles.Footer.Width(width).Render(truncateText(footerHint, width))
}

func truncateText(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxWidth {
		return s
	}
	if maxWidth <= 1 {
		return "…"
	}

	limit := maxWidth - lipgloss.Width("…")
	prefix := ""
	for _, r := range s {
		next := prefix + string(r)
		if lipgloss.Width(next) > limit {
			break
		}
		prefix = next
	}
	return prefix + "…"
}

func wrapLogLines(lines []string, width int) string {
	if width <= 0 {
		return strings.Join(lines, "\n")
	}

	wrapStyle := lipgloss.NewStyle().Width(width)
	out := make([]string, 0, len(lines)*2)
	for _, line := range lines {
		wrapped := wrapStyle.Render(line)
		out = append(out, strings.Split(wrapped, "\n")...)
	}

	return strings.Join(out, "\n")
}

func helpLines(dev bool, topic string) []string {
	lines := []string{}
	for _, section := range ui.Sections(dev) {
		if !ui.SectionMatches(section, topic) {
			continue
		}
		lines = append(lines, styles.Warn.Bold(true).Render(section.Name))
		for _, cmd := range section.Commands {
			wrapped := ui.WrapText(cmd.Help, 46)
			lines = append(lines, fmt.Sprintf("  %-22s %s", cmd.Usage(), wrapped[0]))
			for _, extra := range wrapped[1:] {
				lines = append(lines, fmt.Sprintf("  %-22s %s", "", extra))
			}
		}
		lines = append(lines, "")
	}
	if len(lines) == 0 {
		return []string{styles.Dim.Render("No help for that topic.")}
	}
	return lines
}

func formatEvent(e engine.Event) string {
	switch ev := e.(type) {
	case engine.ExplorationResult:
		switch ev.Kind {
		case "treasure":
			return styles.Success.Render("You uncover a hidden treasure cache.")
		case "item":
			return styles.Info.Render("You find a useful item.")
		case "gold":
			return styles.Info.Render("You discover scattered gold.")
		default:
			return styles.Dim.Render("The path yields nothing this time.")
		}
	case engine.EncounterStarted:
		name := ev.Name
		if name == "" {
			name = prettyID(ev.EnemyID)
		}
		return styles.Warn.Render("Encounter: " + name)
	case engine.DamageDealt:
		if ev.Target == "player" {
			return styles.Error.Render(fmt.Sprintf("You take %d damage (%d HP left)", ev.Amount, ev.HPLeft))
		}
		return styles.Success.Render(fmt.Sprintf("You deal %d damage (%d enemy HP left)", ev.Amount, ev.HPLeft))
	case engine.EnemyDefeated:
		return styles.Success.Render(fmt.Sprintf("Defeated %s • +%d XP • +%d gold", prettyID(ev.EnemyID), ev.XP, ev.Gold))
	case engine.PlayerDefeated:
		return styles.Error.Render("You were defeated.")
	case engine.XPGained:
		return styles.Info.Render(fmt.Sprintf("+%d XP", ev.Amount))
	case engine.LevelUp:
		return styles.Success.Bold(true).Render(fmt.Sprintf("Level up! Now level %d (Max HP %d)", ev.NewLevel, ev.NewMaxHP))
	case engine.ItemAdded:
		return styles.Info.Render(fmt.Sprintf("Obtained %s x%d", itemDisplayName(ev.ItemID), ev.Count))
	case engine.ItemRemoved:
		return styles.Dim.Render(fmt.Sprintf("Used %s x%d", itemDisplayName(ev.ItemID), ev.Count))
	case engine.GoldGained:
		return styles.Success.Render(fmt.Sprintf("+%d gold", ev.Amount))
	case engine.SPSpent:
		return styles.Dim.Render(fmt.Sprintf("Spent %d SP", ev.Amount))
	case engine.HPRestored:
		return styles.Success.Render(fmt.Sprintf("Restored %d HP", ev.Amount))
	case engine.SPRestored:
		return styles.Info.Render(fmt.Sprintf("Restored %d SP", ev.Amount))
	case engine.Traveled:
		return styles.Info.Render("Traveled to " + ev.Name)
	case engine.PlayerRespawned:
		return styles.Warn.Render(fmt.Sprintf("You wake in the Starting Village, %d gold lighter", ev.GoldLost))
	case engine.ItemPurchased:
		return styles.Success.Render(fmt.Sprintf("Bought %s for %d gold", itemDisplayName(ev.ItemID), ev.Price))
	case engine.ItemSold:
		return styles.Info.Render(fmt.Sprintf("Sold %s for %d gold", itemDisplayName(ev.ItemID), ev.Price))
	case engine.ItemDropped:
		return styles.Dim.Render(fmt.Sprintf("Dropped %s x%d", itemDisplayName(ev.ItemID), ev.Count))
	case engine.InnRested:
		return styles.Success.Render(fmt.Sprintf("Rested at the inn for %d gold", ev.Cost))
	case engine.ItemEquipped:
		if ev.Replaced != "" {
			return styles.Success.Render(fmt.Sprintf("Equipped %s (returned %s)", itemDisplayName(ev.ItemID), itemDisplayName(ev.Replaced)))
		}
		return styles.Success.Render("Equipped " + itemDisplayName(ev.ItemID))
	case engine.ItemUnequipped:
		return styles.Dim.Render("Unequipped " + itemDisplayName(ev.ItemID))
	case engine.QuestCompleted:
		return styles.Success.Bold(true).Render(fmt.Sprintf("Bounty complete: %s • +%d gold • +%d XP", ev.Name, ev.RewardGold, ev.RewardXP))
	case engine.StatusApplied:
		who := "You"
		if ev.Target == "enemy" {
			who = "Enemy"
		}
		return styles.Info.Render(fmt.Sprintf("%s gained %s x%d (%d turns)", who, prettyID(ev.StatusID), ev.Stacks, ev.Turns))
	case engine.StatusTicked:
		who := "You"
		if ev.Target == "enemy" {
			who = "Enemy"
		}
		if ev.Damage > 0 {
			return styles.Warn.Render(fmt.Sprintf("%s took %d %s damage", who, ev.Damage, prettyID(ev.StatusID)))
		}
		return styles.Success.Render(fmt.Sprintf("%s recovered %d HP from %s", who, ev.Heal, prettyID(ev.StatusID)))
	case engine.Fled:
		return styles.Dim.Render("You escaped the encounter.")
	case engine.FleeFailed:
		return styles.Warn.Render(fmt.Sprintf("You failed to flee (%d%% chance).", ev.Chance))
	case engine.EncounterTimedOut:
		return styles.Warn.Render("The fight drags on; you disengage.")
	case engine.SkillPointGained:
		return styles.Info.Render(fmt.Sprintf("+%d skill point(s)", ev.Amount))
	case engine.SkillUsed:
		return styles.Info.Render(fmt.Sprintf("Cast %s (%d SP)", ev.Name, ev.Cost))
	case engine.SkillUnlocked:
		return styles.Success.Render(fmt.Sprintf("%s is now rank %d", ev.Name, ev.Rank))
	case engine.MasteryUpgraded:
		return styles.Success.Render(fmt.Sprintf("%s mastery is now %d", ev.Name, ev.Mastery))
	case engine.SkillsRespecced:
		return styles.Info.Render(fmt.Sprintf("Respec: +%d points for %d gold", ev.Points, ev.Gold))
	default:
		return styles.Dim.Render("Event: " + e.EventType())
	}
}

func itemDisplayName(itemID string) string {
	if it, ok := engine.Items[engine.NormalizeItemID(itemID)]; ok {
		return it.Name
	}
	return prettyID(itemID)
}

func prettyID(id string) string {
	parts := strings.Fields(strings.ReplaceAll(id, "_", " "))
	for i, part := range parts {
		runes := []rune(strings.ToLower(part))
		if len(runes) == 0 {
			continue
		}
		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}
	return strings.Join(parts, " ")
}

func simpleBar(cur, maxV, width int) string {
	if width <= 0 {
		return "[]"
	}
	filled := ui.BarFill(cur, maxV, width)
	return "[" + strings.Repeat(ui.ActiveGlyphs.BarDot, filled) + strings.Repeat(" ", width-filled) + "]"
}

func ratioBar(cur, maxV, width int) string {
	if width <= 0 {
		return "[]"
	}
	filled := ui.BarFill(cur, maxV, width)
	return "[" + strings.Repeat(ui.ActiveGlyphs.BarFull, filled) + strings.Repeat(ui.ActiveGlyphs.BarEmpty, width-filled) + "]"
}

func (m model) renderSidePanel(outerWidth, contentHeight int) string {
	switch m.panel {
	case panelShop:
		return renderShopPanel(m.state, outerWidth, contentHeight)
	case panelQuest:
		return renderQuestPanel(m.state, outerWidth, contentHeight)
	case panelArcana:
		return renderArcanaPanel(outerWidth, contentHeight)
	default:
		return m.renderPackPanel(outerWidth, contentHeight)
	}
}

func panelBox(lines []string, outerWidth, contentHeight int) string {
	contentWidth := max(1, outerWidth-styles.InventoryPanel.GetHorizontalFrameSize())
	return styles.InventoryPanel.Width(contentWidth).Height(max(1, contentHeight)).Render(strings.Join(lines, "\n"))
}

func renderShopPanel(state *engine.State, outerWidth, contentHeight int) string {
	loc := engine.GetLocation(state.Meta.Location)
	lines := []string{styles.Title.Render("Shop"), styles.Dim.Render(loc.Name), ""}
	stock := engine.ShopStock(state)
	if stock == nil {
		lines = append(lines, styles.Dim.Render("There is no shop here."))
		return panelBox(lines, outerWidth, contentHeight)
	}

	lines = append(lines,
		fmt.Sprintf("%d gold", state.Player.Gold),
		styles.Dim.Render(fmt.Sprintf("restock in %d commands", engine.RestockIn(state))),
		"",
	)
	for _, id := range stock {
		item := engine.Items[id]
		lines = append(lines, fmt.Sprintf("%-20s %3dg", item.Name, item.Price))
	}
	lines = append(lines, "", styles.Dim.Render("buy <id> · sell <id>"))
	return panelBox(lines, outerWidth, contentHeight)
}

func renderQuestPanel(state *engine.State, outerWidth, contentHeight int) string {
	q, progress, target := engine.ActiveQuest(state)
	lines := []string{
		styles.Title.Render("Bounty"),
		"",
		fmt.Sprintf("%s  %d/%d", q.Name, progress, target),
		styles.Dim.Render(q.Description),
		"",
		styles.Dim.Render(fmt.Sprintf("Reward: %d gold, %d XP",
			q.RewardGold+q.RewardGoldPer*state.Meta.QuestsCompleted,
			q.RewardXP+q.RewardXPPer*state.Meta.QuestsCompleted)),
	}
	return panelBox(lines, outerWidth, contentHeight)
}

func renderArcanaPanel(outerWidth, contentHeight int) string {
	lines := make([]string, 0, 2+len(ui.DevCommands)+2)
	lines = append(lines, styles.Title.Render("Arcane Console"), "")
	for _, cmd := range ui.DevCommands {
		lines = append(lines, fmt.Sprintf("%-22s %s", cmd.Usage(), cmd.Help))
	}
	lines = append(lines, "", styles.Dim.Render("lock closes the console"))
	return panelBox(lines, outerWidth, contentHeight)
}

func renderMapPanel(state *engine.State, outerWidth, contentHeight int) string {
	contentWidth := max(1, outerWidth-styles.InventoryPanel.GetHorizontalFrameSize())
	lines := make([]string, 0, contentHeight)

	if state.Expedition != nil {
		exp := state.Expedition
		lines = append(lines,
			styles.Title.Render("Expedition"),
			styles.Dim.Render(fmt.Sprintf("danger %d · %s", exp.Danger, locationName(state))),
			"",
		)

		visible := map[string]bool{}
		for id, node := range exp.Nodes {
			if node.Visited {
				visible[id] = true
				for _, link := range node.Links {
					visible[link] = true
				}
			}
		}
		cur := exp.Nodes[exp.Current]
		for _, row := range engine.ExpeditionMap(exp) {
			var b strings.Builder
			for _, node := range row {
				switch {
				case node == nil:
					b.WriteString("  ")
				case cur != nil && node.ID == cur.ID:
					b.WriteString(styles.Prompt.Render(ui.ActiveGlyphs.Current) + " ")
				case node.Visited:
					b.WriteString(mapNodeStyle(node.Kind).Render(ui.NodeGlyph(node.Kind)) + " ")
				case visible[node.ID]:
					b.WriteString(styles.Dim.Render(ui.ActiveGlyphs.Unknown) + " ")
				default:
					b.WriteString("  ")
				}
			}
			lines = append(lines, truncateText(strings.TrimRight(b.String(), " "), contentWidth))
		}
		lines = append(lines, "", styles.Dim.Render(truncateText(ui.MapLegend(), contentWidth)))
	} else {
		lines = append(lines, styles.Title.Render("Map"), "")
		for _, loc := range engine.LocationList() {
			marker := "  "
			if loc.ID == state.Meta.Location {
				marker = "▸ "
			}
			suffix := ""
			if state.Player.Level < loc.MinLevel {
				suffix = fmt.Sprintf(" (Lv %d)", loc.MinLevel)
			}
			lines = append(lines, truncateText(marker+loc.Name+suffix, contentWidth))
		}
	}

	if len(lines) > contentHeight {
		lines = lines[:max(1, contentHeight)]
	}
	return styles.InventoryPanel.Width(outerWidth).Height(max(1, contentHeight)).Render(strings.Join(lines, "\n"))
}

func locationName(state *engine.State) string {
	return engine.GetLocation(state.Meta.Location).Name
}

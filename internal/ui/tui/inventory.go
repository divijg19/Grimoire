package tui

import (
	"fmt"
	"sort"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/divijg19/Grimoire/internal/engine"
)

type inventoryFocus int

const (
	invFocusList inventoryFocus = iota
	invFocusSearch
)

type invCategory int

const (
	invAll invCategory = iota
	invConsumables
	invWeapons
	invArmor
	invLoot
	invCategoryCount
)

type invSort int

const (
	invSortName invSort = iota
	invSortType
	invSortCount
	invSortValue
	invSortCountModes
)

var invCategoryNames = []string{"All", "Consumables", "Weapons", "Armor", "Loot"}
var invSortNames = []string{"name", "type", "count", "value"}

type invEntry struct {
	ID    string
	Item  engine.Item
	Count int
}

type confirmAction struct {
	kind   string // sell, drop
	itemID string
	prompt string
}

type inventoryOverlay struct {
	search    textinput.Model
	focus     inventoryFocus
	category  invCategory
	sortMode  invSort
	cursor    int
	offset    int
	message   string
	confirm   *confirmAction
	lastClick int
}

func newInventoryOverlay() inventoryOverlay {
	search := textinput.New()
	search.Placeholder = "search items"
	search.Prompt = "/ "
	search.CharLimit = 64
	return inventoryOverlay{search: search, lastClick: -1}
}

func (o *inventoryOverlay) open() {
	o.focus = invFocusList
	o.search.SetValue("")
	o.search.Blur()
	o.message = ""
	o.confirm = nil
	o.cursor = 0
	o.offset = 0
}

func (o inventoryOverlay) searching() bool {
	return o.focus == invFocusSearch
}

func inventoryEntries(state *engine.State) []invEntry {
	entries := make([]invEntry, 0, len(state.Player.Inventory))
	for id, count := range state.Player.Inventory {
		item, ok := engine.Items[id]
		if !ok {
			item = engine.Item{ID: id, Name: prettyID(id)}
		}
		entries = append(entries, invEntry{ID: id, Item: item, Count: count})
	}
	return entries
}

func matchesCategory(e invEntry, cat invCategory) bool {
	switch cat {
	case invConsumables:
		return e.Item.HPMax > 0 || e.Item.SPMax > 0
	case invWeapons:
		return e.Item.Slot == engine.SlotWeapon
	case invArmor:
		return e.Item.Slot == engine.SlotArmor
	case invLoot:
		return e.Item.Slot == "" && e.Item.HPMax == 0 && e.Item.SPMax == 0
	default:
		return true
	}
}

func (o inventoryOverlay) filteredEntries(state *engine.State) []invEntry {
	query := strings.ToLower(strings.TrimSpace(o.search.Value()))
	entries := make([]invEntry, 0, len(state.Player.Inventory))
	for _, e := range inventoryEntries(state) {
		if !matchesCategory(e, o.category) {
			continue
		}
		if query != "" &&
			!strings.Contains(strings.ToLower(e.Item.Name), query) &&
			!strings.Contains(strings.ToLower(e.ID), query) {
			continue
		}
		entries = append(entries, e)
	}

	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		switch o.sortMode {
		case invSortType:
			at, bt := inventoryTypeLabel(a.Item), inventoryTypeLabel(b.Item)
			if at != bt {
				return at < bt
			}
			return a.Item.Name < b.Item.Name
		case invSortCount:
			if a.Count != b.Count {
				return a.Count > b.Count
			}
			return a.Item.Name < b.Item.Name
		case invSortValue:
			if a.Item.Price != b.Item.Price {
				return a.Item.Price > b.Item.Price
			}
			return a.Item.Name < b.Item.Name
		default:
			return a.Item.Name < b.Item.Name
		}
	})
	return entries
}

func (o inventoryOverlay) selectedEntry(state *engine.State) (invEntry, bool) {
	entries := o.filteredEntries(state)
	if len(entries) == 0 || o.cursor < 0 || o.cursor >= len(entries) {
		return invEntry{}, false
	}
	return entries[o.cursor], true
}

func (o *inventoryOverlay) focusItem(state *engine.State, id string) {
	o.category = invAll
	o.search.SetValue("")
	entries := o.filteredEntries(state)
	for i, e := range entries {
		if e.ID == id {
			o.cursor = i
			o.offset = 0
			return
		}
	}
}

func (o *inventoryOverlay) clamp(state *engine.State) {
	n := len(o.filteredEntries(state))
	if n == 0 {
		o.cursor, o.offset = 0, 0
		return
	}
	if o.cursor >= n {
		o.cursor = n - 1
	}
	if o.cursor < 0 {
		o.cursor = 0
	}
	if o.offset > o.cursor {
		o.offset = o.cursor
	}
}

func (o *inventoryOverlay) move(delta, height int, state *engine.State) {
	o.cursor += delta
	o.clamp(state)
	if height > 0 {
		if o.cursor < o.offset {
			o.offset = o.cursor
		}
		if o.cursor >= o.offset+height {
			o.offset = o.cursor - height + 1
		}
	}
}

func inventoryTypeLabel(item engine.Item) string {
	switch {
	case item.Slot == engine.SlotWeapon:
		return "Weapon"
	case item.Slot == engine.SlotArmor:
		return "Armor"
	case item.HPMax > 0 || item.SPMax > 0:
		return "Consumable"
	default:
		return "Loot"
	}
}

func inventoryEffectText(item engine.Item) string {
	parts := []string{}
	if item.HPMax > 0 {
		if item.HPMin == item.HPMax {
			parts = append(parts, fmt.Sprintf("Restores %d HP", item.HPMax))
		} else {
			parts = append(parts, fmt.Sprintf("Restores %d–%d HP", item.HPMin, item.HPMax))
		}
	}
	if item.SPMax > 0 {
		if item.SPMin == item.SPMax {
			parts = append(parts, fmt.Sprintf("%d SP", item.SPMax))
		} else {
			parts = append(parts, fmt.Sprintf("%d–%d SP", item.SPMin, item.SPMax))
		}
	}
	if item.Attack > 0 {
		parts = append(parts, fmt.Sprintf("+%d attack", item.Attack))
	}
	if item.Defense > 0 {
		parts = append(parts, fmt.Sprintf("+%d defense", item.Defense))
	}
	if len(parts) == 0 {
		return "No special effect. A trophy, a trade good, or future crafting material."
	}
	return strings.Join(parts, " and ") + "."
}

// ================================
// Overlay rendering
// ================================

func (m model) inventoryPanelSize() (innerW, innerH int) {
	availW, availH := renderArea(m.width, m.height)
	innerW = max(1, availW-styles.OverlayPanel.GetHorizontalFrameSize())
	innerH = max(1, availH-styles.OverlayPanel.GetVerticalFrameSize())
	return innerW, innerH
}

func (m model) inventoryBodyHeight() int {
	_, innerH := m.inventoryPanelSize()
	return max(1, innerH-5) // header, tabs, search, message, footer
}

func (m model) inventoryListWidth() int {
	innerW, _ := m.inventoryPanelSize()
	if innerW < 80 {
		return innerW
	}
	detailW := min(40, max(24, innerW/3))
	return max(20, innerW-detailW-1)
}

func (m model) renderInventoryOverlay() string {
	o := m.inventory
	innerW, innerH := m.inventoryPanelSize()
	bodyH := m.inventoryBodyHeight()
	listW := m.inventoryListWidth()
	detailW := innerW - listW - 1

	loc := engine.GetLocation(m.state.Meta.Location)
	header := styles.Title.Render("Pack & Gear") + "  " +
		styles.Dim.Render(fmt.Sprintf("%d gold · %s", m.state.Player.Gold, loc.Name))

	entries := o.filteredEntries(m.state)
	tabs := renderInventoryTabs(entries, o.category)
	search := o.searchLine()

	list := o.renderInventoryList(m.state, listW, bodyH)
	body := list
	if detailW > 10 {
		detail := o.renderInventoryDetail(m.state, detailW, bodyH)
		body = lipgloss.JoinHorizontal(lipgloss.Top, list, styles.Dim.Render("│"), detail)
	}

	message := o.messageLine()
	footer := styles.Dim.Render(truncateText(
		"↑↓ select · ←→ category · / search · o sort ("+invSortNames[o.sortMode]+") · u use · e equip · s sell · d drop · Esc close",
		innerW,
	))

	lines := []string{truncateText(header, innerW), truncateText(tabs, innerW), search, body, message, footer}
	availW, _ := renderArea(m.width, m.height)
	return styles.OverlayPanel.Width(availW).Height(innerH).Render(strings.Join(lines, "\n"))
}

func (o inventoryOverlay) searchLine() string {
	if o.searching() {
		return o.search.View()
	}
	if o.search.Value() != "" {
		return styles.Dim.Render("/ " + o.search.Value())
	}
	return styles.Dim.Render("/ search")
}

func (o inventoryOverlay) messageLine() string {
	if o.confirm != nil {
		return styles.Warn.Render(o.confirm.prompt + "  [y/N]")
	}
	return o.message
}

func renderInventoryTabs(entries []invEntry, active invCategory) string {
	parts := make([]string, 0, int(invCategoryCount))
	for cat := invCategory(0); cat < invCategoryCount; cat++ {
		count := 0
		for _, e := range entries {
			if matchesCategory(e, cat) {
				count++
			}
		}
		label := fmt.Sprintf("%s %d", invCategoryNames[cat], count)
		if cat == active {
			parts = append(parts, styles.SelectedTab.Render(label))
		} else {
			parts = append(parts, styles.Dim.Render(label))
		}
	}
	return strings.Join(parts, "  ")
}

func (o inventoryOverlay) renderInventoryList(state *engine.State, width, height int) string {
	entries := o.filteredEntries(state)
	lines := make([]string, 0, height)

	if len(entries) == 0 {
		lines = append(lines, styles.Dim.Render("No items match."))
	}

	nameW := max(8, width-16)
	for i := o.offset; i < len(entries) && len(lines) < height; i++ {
		e := entries[i]
		marker := "  "
		if i == o.cursor {
			marker = "▸ "
		}
		badge := ""
		if state.Player.Weapon == e.ID || state.Player.Armor == e.ID {
			badge = " E"
		}
		row := fmt.Sprintf("%s%s x%-2d %3dg%s",
			marker,
			truncateText(e.Item.Name, nameW),
			e.Count,
			e.Item.Price,
			badge,
		)
		row = truncateText(row, width)
		if i == o.cursor {
			row = styles.SelectedRow.Render(padRightDisplay(row, width))
		}
		lines = append(lines, row)
	}

	for len(lines) < height {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func (o inventoryOverlay) renderInventoryDetail(state *engine.State, width, height int) string {
	e, ok := o.selectedEntry(state)
	if !ok {
		return styles.Dim.Render("Select an item.")
	}

	lines := []string{
		styles.Title.Render(e.Item.Name),
		styles.Dim.Render(inventoryTypeLabel(e.Item) + fmt.Sprintf(" · x%d · %d gold", e.Count, e.Item.Price)),
		"",
	}
	effect := lipgloss.NewStyle().Width(width).Render(inventoryEffectText(e.Item))
	lines = append(lines, strings.Split(effect, "\n")...)

	if e.Item.Slot != "" {
		lines = append(lines, "")
		cur, has := engine.EquippedItem(&state.Player, e.Item.Slot)
		switch {
		case has && cur.ID != e.ID:
			diff := e.Item.Attack - cur.Attack
			if e.Item.Slot == engine.SlotArmor {
				diff = e.Item.Defense - cur.Defense
			}
			lines = append(lines, styles.Dim.Render(fmt.Sprintf("vs %s: %+d", cur.Name, diff)))
		case has:
			lines = append(lines, styles.Success.Render("Currently equipped"))
		default:
			lines = append(lines, styles.Dim.Render("Nothing equipped in this slot"))
		}
	}

	lines = append(lines, "", styles.Dim.Render("Actions"))
	actions := []string{}
	if e.Item.HPMax > 0 || e.Item.SPMax > 0 {
		actions = append(actions, "[u]se")
	}
	if e.Item.Slot != "" {
		actions = append(actions, "[e]quip")
	}
	if e.Item.Price > 0 {
		actions = append(actions, "[s]ell")
	}
	actions = append(actions, "[d]rop")
	lines = append(lines, strings.Join(actions, "  "))

	for len(lines) < height {
		lines = append(lines, "")
	}
	if len(lines) > height {
		lines = lines[:height]
	}
	return strings.Join(lines, "\n")
}

// ================================
// Input handling
// ================================

func (m *model) openInventory() {
	m.overlay = overlayInventory
	m.inventory.open()
}

func (m model) updateInventory(msg tea.Msg) (tea.Model, tea.Cmd) {
	o := &m.inventory
	bodyH := m.inventoryBodyHeight()

	if o.confirm != nil {
		if key, ok := msg.(tea.KeyPressMsg); ok {
			switch key.String() {
			case "y", "Y", "enter":
				m.resolveInventoryConfirm(true)
			case "n", "N", "esc":
				o.confirm = nil
			}
			return m, nil
		}
	}

	if o.searching() {
		if key, ok := msg.(tea.KeyPressMsg); ok {
			switch key.String() {
			case "esc":
				o.search.SetValue("")
				o.focus = invFocusList
				o.search.Blur()
				o.clamp(m.state)
				return m, nil
			case "enter":
				o.focus = invFocusList
				o.search.Blur()
				return m, nil
			}
		}
		var cmd tea.Cmd
		o.search, cmd = o.search.Update(msg)
		o.clamp(m.state)
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			m.overlay = overlayNone
		case "i", "q":
			m.overlay = overlayNone
		case "/":
			o.focus = invFocusSearch
			o.search.Focus()
		case "up", "k":
			o.move(-1, bodyH, m.state)
		case "down", "j":
			o.move(1, bodyH, m.state)
		case "pgup":
			o.move(-bodyH, bodyH, m.state)
		case "pgdown":
			o.move(bodyH, bodyH, m.state)
		case "home":
			o.cursor, o.offset = 0, 0
		case "end":
			o.cursor = max(0, len(o.filteredEntries(m.state))-1)
			o.move(0, bodyH, m.state)
		case "left", "h":
			o.category = (o.category + invCategoryCount - 1) % invCategoryCount
			o.cursor, o.offset = 0, 0
		case "right", "l":
			o.category = (o.category + 1) % invCategoryCount
			o.cursor, o.offset = 0, 0
		case "o":
			o.sortMode = (o.sortMode + 1) % invSortCountModes
			o.cursor, o.offset = 0, 0
		case "u":
			m.inventoryAction("use")
		case "e":
			m.inventoryAction("equip")
		case "s":
			m.inventoryAction("sell")
		case "d":
			m.inventoryAction("drop")
		case "enter":
			m.inventoryAction("primary")
		}

	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			o.move(-3, bodyH, m.state)
		case tea.MouseWheelDown:
			o.move(3, bodyH, m.state)
		default:
			return m, nil
		}

	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft {
			m.inventoryClick(msg.X, msg.Y, bodyH)
		}
	}

	return m, nil
}

func (m *model) inventoryClick(x, y, bodyH int) {
	o := &m.inventory
	listW := m.inventoryListWidth()
	top := outerMarginTop + 1 + 3 // border + header/tabs/search
	if x < outerMarginLeft+1 || x >= outerMarginLeft+1+listW || y < top || y >= top+bodyH {
		return
	}

	index := o.offset + (y - top)
	entries := o.filteredEntries(m.state)
	if index < 0 || index >= len(entries) {
		return
	}
	if o.cursor == index {
		m.inventoryAction("primary")
		return
	}
	o.cursor = index
}

func (m *model) inventoryAction(kind string) {
	e, ok := m.inventory.selectedEntry(m.state)
	if !ok {
		return
	}
	inCombat := m.state.Encounter != nil

	if inCombat && kind != "use" && kind != "primary" {
		m.inventory.message = styles.Warn.Render("Not available during an encounter.")
		return
	}

	switch kind {
	case "use":
		var (
			events engine.Events
			err    error
		)
		if inCombat {
			events, err = engine.CombatUseItem(m.state, e.ID, m.rng)
		} else {
			events, err = engine.UseItem(m.state, e.ID, m.rng)
		}
		m.finishInventoryAction(events, err, "Used "+e.Item.Name)
	case "equip":
		events, err := engine.EquipItem(m.state, e.ID)
		m.finishInventoryAction(events, err, "Equipped "+e.Item.Name)
	case "sell":
		m.inventory.confirm = &confirmAction{
			kind:   "sell",
			itemID: e.ID,
			prompt: fmt.Sprintf("Sell %s for %d gold?", e.Item.Name, max(1, e.Item.Price/2)),
		}
	case "drop":
		m.inventory.confirm = &confirmAction{
			kind:   "drop",
			itemID: e.ID,
			prompt: fmt.Sprintf("Drop %s?", e.Item.Name),
		}
	case "primary":
		switch {
		case e.Item.Slot != "":
			if inCombat {
				m.inventory.message = styles.Warn.Render("You cannot change equipment mid-fight.")
				return
			}
			m.inventoryAction("equip")
		case e.Item.HPMax > 0 || e.Item.SPMax > 0:
			m.inventoryAction("use")
		default:
			m.inventory.message = styles.Dim.Render("Loot has no direct use. Sell or drop it.")
		}
	}
}

func (m *model) resolveInventoryConfirm(yes bool) {
	c := m.inventory.confirm
	m.inventory.confirm = nil
	if !yes || c == nil {
		return
	}

	switch c.kind {
	case "sell":
		events, err := engine.SellItem(m.state, c.itemID)
		m.finishInventoryAction(events, err, "Sold "+itemDisplayName(c.itemID))
	case "drop":
		events, err := engine.DropItem(m.state, c.itemID)
		m.finishInventoryAction(events, err, "Dropped "+itemDisplayName(c.itemID))
	}
}

func (m *model) finishInventoryAction(events engine.Events, err error, success string) {
	if err != nil {
		m.inventory.message = styles.Error.Render("Error: " + err.Error())
		return
	}
	for _, e := range events {
		m.addLines(formatEvent(e))
	}
	if m.store != nil {
		if saveErr := m.store.Save(m.state); saveErr != nil {
			m.inventory.message = styles.Error.Render("Auto-save failed: " + saveErr.Error())
			return
		}
	}
	m.inventory.clamp(m.state)
	m.inventory.message = styles.Success.Render(success)
}

func padRightDisplay(s string, width int) string {
	if w := lipgloss.Width(s); w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/divijg19/Grimoire/internal/engine"
)

type pickerEntry struct {
	ID       string
	Name     string
	Badge    string
	Detail   []string
	Disabled bool
	Reason   string
}

type pickerOverlay struct {
	title   string
	action  string
	entries []pickerEntry

	search    textinput.Model
	searching bool
	cursor    int
	offset    int
	message   string
	lastClick int
}

func newPickerOverlay() pickerOverlay {
	search := textinput.New()
	search.Placeholder = "filter"
	search.Prompt = "/ "
	search.CharLimit = 64
	return pickerOverlay{search: search, lastClick: -1}
}

func (o *pickerOverlay) open(title, action string, entries []pickerEntry) {
	o.title = title
	o.action = action
	o.entries = entries
	o.search.SetValue("")
	o.search.Blur()
	o.searching = false
	o.cursor = 0
	o.offset = 0
	o.message = ""
	o.lastClick = -1
}

func (o pickerOverlay) filtered() []pickerEntry {
	query := strings.ToLower(strings.TrimSpace(o.search.Value()))
	if query == "" {
		return o.entries
	}
	out := make([]pickerEntry, 0, len(o.entries))
	for _, e := range o.entries {
		if strings.Contains(strings.ToLower(e.Name), query) || strings.Contains(strings.ToLower(e.ID), query) {
			out = append(out, e)
		}
	}
	return out
}

func (o pickerOverlay) selected() (pickerEntry, bool) {
	entries := o.filtered()
	if len(entries) == 0 || o.cursor < 0 || o.cursor >= len(entries) {
		return pickerEntry{}, false
	}
	return entries[o.cursor], true
}

func (o *pickerOverlay) clamp() {
	n := len(o.filtered())
	if n == 0 {
		o.cursor, o.offset = 0, 0
		return
	}
	o.cursor = min(max(o.cursor, 0), n-1)
	if o.offset > o.cursor {
		o.offset = o.cursor
	}
}

func (o *pickerOverlay) move(delta, rows int) {
	o.cursor += delta
	o.clamp()
	rows = max(1, rows)
	if o.cursor < o.offset {
		o.offset = o.cursor
	}
	if o.cursor >= o.offset+rows {
		o.offset = o.cursor - rows + 1
	}
}

// ================================
// Entry sources
// ================================

func (m model) pickerEntries(action string) []pickerEntry {
	switch action {
	case "travel":
		if m.state.Expedition != nil && !m.state.Expedition.Complete {
			nodes := engine.AdjacentNodes(m.state)
			out := make([]pickerEntry, 0, len(nodes))
			for _, node := range nodes {
				loc := engine.GetLocation(node.Location)
				detail := []string{fmt.Sprintf("%s · %s", loc.Name, strings.ToUpper(node.Kind))}
				switch {
				case node.Cleared:
					detail = append(detail, "Cleared")
				case node.Visited:
					detail = append(detail, "Visited")
				default:
					detail = append(detail, "Unexplored")
				}
				out = append(out, pickerEntry{
					ID: node.ID, Name: node.Name,
					Badge: strings.ToUpper(node.Kind), Detail: detail,
				})
			}
			return out
		}
		locations := engine.LocationList()
		out := make([]pickerEntry, 0, len(locations))
		for _, loc := range locations {
			detail := []string{loc.Description}
			services := []string{}
			if loc.Shop {
				services = append(services, "shop")
			}
			if loc.Inn {
				services = append(services, "inn")
			}
			if len(services) > 0 {
				detail = append(detail, "Services: "+strings.Join(services, ", "))
			}
			if len(loc.Enemies) > 0 {
				names := make([]string, 0, len(loc.Enemies))
				for _, id := range loc.Enemies {
					names = append(names, prettyID(id))
				}
				detail = append(detail, "Enemies: "+strings.Join(names, ", "))
			}
			locked := m.state.Player.Level < loc.MinLevel
			reason := ""
			if locked {
				reason = fmt.Sprintf("Requires level %d", loc.MinLevel)
			}
			out = append(out, pickerEntry{
				ID: loc.ID, Name: loc.Name, Badge: fmt.Sprintf("Lv %d+", loc.MinLevel),
				Detail: detail, Disabled: locked, Reason: reason,
			})
		}
		return out

	case "use":
		out := []pickerEntry{}
		for _, id := range m.packItemIDs() {
			item := engine.Items[id]
			if item.HPMax == 0 && item.SPMax == 0 {
				continue
			}
			out = append(out, pickerEntry{
				ID: id, Name: item.Name, Badge: fmt.Sprintf("x%d", m.state.Player.Inventory[id]),
				Detail: []string{inventoryEffectText(item)},
			})
		}
		return out

	case "equip":
		out := []pickerEntry{}
		for _, id := range m.packItemIDs() {
			item := engine.Items[id]
			if item.Slot == "" {
				continue
			}
			detail := []string{inventoryEffectText(item)}
			if cur, ok := engine.EquippedItem(&m.state.Player, item.Slot); ok {
				detail = append(detail, "Currently equipped: "+cur.Name)
			}
			out = append(out, pickerEntry{
				ID: id, Name: item.Name, Badge: strings.ToUpper(item.Slot[:1]),
				Detail: detail,
			})
		}
		return out

	case "unequip":
		out := []pickerEntry{}
		if item, ok := engine.EquippedItem(&m.state.Player, engine.SlotWeapon); ok {
			out = append(out, pickerEntry{ID: engine.SlotWeapon, Name: item.Name, Badge: "WEAPON",
				Detail: []string{inventoryEffectText(item)}})
		}
		if item, ok := engine.EquippedItem(&m.state.Player, engine.SlotArmor); ok {
			out = append(out, pickerEntry{ID: engine.SlotArmor, Name: item.Name, Badge: "ARMOR",
				Detail: []string{inventoryEffectText(item)}})
		}
		return out

	case "buy":
		stock := engine.ShopStock(m.state)
		out := make([]pickerEntry, 0, len(stock))
		for _, id := range stock {
			item := engine.Items[id]
			out = append(out, pickerEntry{
				ID: id, Name: item.Name, Badge: fmt.Sprintf("%d gold", item.Price),
				Detail:   []string{inventoryEffectText(item)},
				Disabled: m.state.Player.Gold < item.Price,
				Reason:   "Not enough gold",
			})
		}
		return out

	case "sell":
		out := []pickerEntry{}
		for _, id := range m.packItemIDs() {
			item := engine.Items[id]
			if item.Price <= 0 {
				continue
			}
			out = append(out, pickerEntry{
				ID: id, Name: item.Name,
				Badge:  fmt.Sprintf("x%d · %d gold", m.state.Player.Inventory[id], max(1, item.Price/2)),
				Detail: []string{inventoryEffectText(item)},
			})
		}
		return out
	}
	return nil
}

func pickerTitle(action string) string {
	switch action {
	case "travel":
		return "Travel"
	case "use":
		return "Use Item"
	case "equip":
		return "Equip"
	case "unequip":
		return "Unequip"
	case "buy":
		return "Shop · Buy"
	case "sell":
		return "Shop · Sell"
	default:
		return "Choose"
	}
}

func (m *model) openPickerFor(action string) {
	entries := m.pickerEntries(action)
	if len(entries) == 0 {
		m.addLines(styles.Dim.Render("Nothing available for that action."))
		return
	}
	m.overlay = overlayPicker
	m.picker.open(pickerTitle(action), action, entries)
}

// ================================
// Rendering
// ================================

func (m model) pickerBodyHeight() int {
	_, innerH := m.inventoryPanelSize()
	return max(1, innerH-4) // header, search, message, footer
}

func (m model) pickerListWidth() int {
	innerW, _ := m.inventoryPanelSize()
	if innerW < 80 {
		return innerW
	}
	detailW := min(40, max(24, innerW/3))
	return max(20, innerW-detailW-1)
}

func (m model) renderPickerOverlay() string {
	o := m.picker
	innerW, innerH := m.inventoryPanelSize()
	bodyH := m.pickerBodyHeight()
	listW := m.pickerListWidth()
	detailW := innerW - listW - 1

	entries := o.filtered()
	header := styles.Title.Render(o.title) + "  " + styles.Dim.Render(fmt.Sprintf("%d entries", len(entries)))

	search := o.searchLine()
	list := o.renderPickerList(listW, bodyH)
	body := list
	if detailW > 10 {
		body = lipgloss.JoinHorizontal(lipgloss.Top, list, styles.Dim.Render("│"), o.renderPickerDetail(detailW, bodyH))
	}

	message := o.message
	if message == "" {
		message = styles.Dim.Render("Enter choose · / filter · Esc close")
	}
	footer := styles.Dim.Render(truncateText("↑↓ select · PgUp/PgDn · 1–9 quick · mouse click · Esc close", innerW))

	lines := []string{truncateText(header, innerW), search, body, truncateText(message, innerW), footer}
	availW, _ := renderArea(m.width, m.height)
	return styles.OverlayPanel.Width(availW).Height(innerH).Render(strings.Join(lines, "\n"))
}

func (o pickerOverlay) searchLine() string {
	if o.searching {
		return o.search.View()
	}
	if o.search.Value() != "" {
		return styles.Dim.Render("/ " + o.search.Value())
	}
	return styles.Dim.Render("/ filter")
}

func (o pickerOverlay) renderPickerList(width, height int) string {
	entries := o.filtered()
	lines := make([]string, 0, height)
	if len(entries) == 0 {
		lines = append(lines, styles.Dim.Render("Nothing matches."))
	}

	for i := o.offset; i < len(entries) && len(lines) < height; i++ {
		e := entries[i]
		marker := "  "
		if i == o.cursor {
			marker = "▸ "
		}
		badge := ""
		if e.Badge != "" {
			badge = "  " + e.Badge
		}
		row := truncateText(fmt.Sprintf("%s%s%s", marker, e.Name, badge), width)
		if e.Disabled {
			row = styles.Dim.Render(row)
		} else if i == o.cursor {
			row = styles.SelectedRow.Render(padRightDisplay(row, width))
		}
		lines = append(lines, row)
	}
	for len(lines) < height {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func (o pickerOverlay) renderPickerDetail(width, height int) string {
	e, ok := o.selected()
	if !ok {
		return styles.Dim.Render("Select an entry.")
	}

	lines := []string{styles.Title.Render(e.Name)}
	if e.Badge != "" {
		lines = append(lines, styles.Dim.Render(e.Badge))
	}
	lines = append(lines, "")
	for _, d := range e.Detail {
		lines = append(lines, strings.Split(lipgloss.NewStyle().Width(width).Render(d), "\n")...)
	}
	if e.Disabled && e.Reason != "" {
		lines = append(lines, "", styles.Warn.Render(e.Reason))
	}

	for len(lines) < height {
		lines = append(lines, "")
	}
	if len(lines) > height {
		lines = lines[:height]
	}
	return strings.Join(lines, "\n")
}

// ================================
// Input
// ================================

func (m model) updatePicker(msg tea.Msg) (tea.Model, tea.Cmd) {
	o := &m.picker
	rows := m.pickerBodyHeight()

	if o.searching {
		if key, ok := msg.(tea.KeyPressMsg); ok {
			switch key.String() {
			case "esc":
				o.search.SetValue("")
				o.searching = false
				o.search.Blur()
				o.clamp()
				return m, nil
			case "enter":
				o.searching = false
				o.search.Blur()
				return m, nil
			}
		}
		var cmd tea.Cmd
		o.search, cmd = o.search.Update(msg)
		o.clamp()
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc", "q":
			m.overlay = overlayNone
		case "/":
			o.searching = true
			o.search.Focus()
		case "up", "k":
			o.move(-1, rows)
		case "down", "j":
			o.move(1, rows)
		case "pgup":
			o.move(-rows, rows)
		case "pgdown":
			o.move(rows, rows)
		case "home":
			o.cursor, o.offset = 0, 0
		case "end":
			o.cursor = max(0, len(o.filtered())-1)
			o.move(0, rows)
		case "enter":
			m.activatePicker()
		case "1", "2", "3", "4", "5", "6", "7", "8", "9":
			idx := int(msg.String()[0] - '1')
			if idx < len(o.filtered()) {
				o.cursor = idx
				m.activatePicker()
			}
		case "b":
			if o.action == "sell" {
				m.openPickerFor("buy")
			}
		case "s":
			if o.action == "buy" {
				m.openPickerFor("sell")
			}
		}

	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			o.move(-3, rows)
		case tea.MouseWheelDown:
			o.move(3, rows)
		default:
			return m, nil
		}

	case tea.MouseClickMsg:
		if msg.Button != tea.MouseLeft {
			return m, nil
		}
		top := outerMarginTop + 1 + 2 // border + header/search
		index := o.offset + (msg.Y - top)
		if msg.Y < top || index < 0 || index >= len(o.filtered()) {
			return m, nil
		}
		if o.lastClick == index {
			o.cursor = index
			m.activatePicker()
			o.lastClick = -1
			return m, nil
		}
		o.cursor = index
		o.lastClick = index
	}
	return m, nil
}

func (m *model) activatePicker() {
	o := &m.picker
	e, ok := o.selected()
	if !ok {
		return
	}
	if e.Disabled {
		o.message = styles.Warn.Render(e.Reason)
		return
	}

	var (
		events     engine.Events
		err        error
		closeAfter = true
	)

	switch o.action {
	case "travel":
		if m.state.Expedition != nil {
			events, err = engine.TravelNode(m.state, e.ID, m.rng)
		} else {
			events, err = engine.Travel(m.state, e.ID)
		}
	case "use":
		if m.state.Encounter != nil {
			events, err = engine.CombatUseItem(m.state, e.ID, m.rng)
		} else {
			events, err = engine.UseItem(m.state, e.ID, m.rng)
		}
	case "equip":
		events, err = engine.EquipItem(m.state, e.ID)
	case "unequip":
		events, err = engine.UnequipItem(m.state, e.ID)
	case "buy":
		events, err = engine.BuyItem(m.state, e.ID)
		closeAfter = false
	case "sell":
		events, err = engine.SellItem(m.state, e.ID)
		closeAfter = false
	}

	if err != nil {
		o.message = styles.Error.Render("Error: " + err.Error())
		return
	}

	for _, ev := range events {
		m.addEvent(ev)
	}
	if m.store != nil {
		if saveErr := m.store.Save(m.state); saveErr != nil {
			o.message = styles.Error.Render("Auto-save failed: " + saveErr.Error())
			return
		}
	}

	if closeAfter {
		m.overlay = overlayNone
		m.panel = panelPack
		return
	}

	o.entries = m.pickerEntries(o.action)
	o.clamp()
	o.message = styles.Success.Render("Done.")
}

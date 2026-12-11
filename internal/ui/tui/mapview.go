package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/divijg19/Grimoire/internal/engine"
	"github.com/divijg19/Grimoire/internal/ui"
)

var mapFilterNames = []string{"All", "Unvisited", "Chests", "Quests", "Shrines", "Boss"}

const mapFilterCount = 6

type mapOverlay struct {
	cursor        string
	zoom          int
	filter        int
	search        textinput.Model
	searching     bool
	message       string
	lastClick     string
	pendingTravel string
	showLegend    bool
}

func newMapOverlay() mapOverlay {
	search := textinput.New()
	search.Placeholder = "search rooms"
	search.Prompt = "/ "
	search.CharLimit = 64
	return mapOverlay{zoom: 1, search: search}
}

func (o *mapOverlay) open(exp *engine.Expedition) {
	if exp == nil {
		return
	}
	o.cursor = exp.Current
	o.zoom = 1
	o.filter = 0
	o.search.SetValue("")
	o.search.Blur()
	o.searching = false
	o.message = ""
	o.lastClick = ""
	o.pendingTravel = ""
	o.showLegend = false
}

func mapNodeMatches(node *engine.MapNode, filter int, query string) bool {
	if node == nil {
		return false
	}
	if query != "" {
		hay := strings.ToLower(node.Name + " " + node.Kind + " " + node.Location)
		if !strings.Contains(hay, query) {
			return false
		}
	}
	switch filter {
	case 1:
		return !node.Visited
	case 2:
		return node.Kind == engine.NodeChest
	case 3:
		return node.Kind == engine.NodeQuest
	case 4:
		return node.Kind == engine.NodeShrine
	case 5:
		return node.Kind == engine.NodeBoss
	default:
		return true
	}
}

func mapNodeStyle(kind string) lipgloss.Style {
	switch kind {
	case engine.NodeVillage:
		return styles.Warn
	case engine.NodeWild:
		return styles.Success
	case engine.NodeChest:
		return styles.Prompt
	case engine.NodeQuest, engine.NodeShrine:
		return styles.Info
	case engine.NodeBoss:
		return styles.Error
	default:
		return styles.Dim
	}
}

func renderExpeditionGrid(exp *engine.Expedition, cursor string, zoom, filter int, query string) []string {
	if exp == nil {
		return nil
	}

	visible := engine.VisibleNodes(exp)
	rows := engine.ExpeditionMap(exp)
	cellW := zoom + 1
	lines := make([]string, 0, len(rows))

	for _, row := range rows {
		var b strings.Builder
		for x, node := range row {
			if node == nil {
				b.WriteString(strings.Repeat(" ", cellW))
				continue
			}

			var glyph string
			switch {
			case node.ID == exp.Current:
				glyph = ui.ActiveGlyphs.Current
			case node.Visited:
				glyph = ui.NodeGlyph(node.Kind)
			case visible[node.ID]:
				glyph = ui.ActiveGlyphs.Unknown
			default:
				b.WriteString(strings.Repeat(" ", cellW))
				continue
			}

			linkedRight := false
			if x+1 < len(row) && row[x+1] != nil && linked(exp.Nodes[node.ID], row[x+1].ID) {
				linkedRight = true
			}
			cell := glyph + strings.Repeat(" ", cellW-1)
			if linkedRight {
				cell = glyph + strings.Repeat(ui.ActiveGlyphs.LinkH, cellW-1)
			}

			switch {
			case node.ID == cursor:
				cell = styles.SelectedRow.Render(padRightDisplay(cell, cellW))
			case !mapNodeMatches(node, filter, query):
				cell = styles.Dim.Render(cell)
			default:
				cell = mapNodeStyle(node.Kind).Render(cell)
			}

			b.WriteString(cell)
		}
		lines = append(lines, strings.TrimRight(b.String(), " "))
	}
	return lines
}

func linked(node *engine.MapNode, id string) bool {
	if node == nil {
		return false
	}
	for _, link := range node.Links {
		if link == id {
			return true
		}
	}
	return false
}

func mapBodySize(innerW, innerH int) (gridW, detailW, bodyH int) {
	bodyH = max(1, innerH-5) // header, tabs, search, message, footer
	gridW = innerW
	if innerW >= 80 {
		detailW = min(40, max(26, innerW/3))
		gridW = innerW - detailW - 1
	}
	return gridW, detailW, bodyH
}

// ================================
// Overlay rendering
// ================================

func (m model) renderMapOverlay() string {
	o := m.mapOverlay
	exp := m.state.Expedition
	if exp == nil {
		return styles.Dim.Render("No expedition.")
	}
	innerW, innerH := m.inventoryPanelSize()
	gridW, detailW, bodyH := mapBodySize(innerW, innerH)

	summary := engine.ExpeditionSummaryOf(exp)
	where := exp.Current
	if node := exp.Nodes[exp.Current]; node != nil {
		where = node.Name
	}
	header := styles.Title.Render("Map · "+where) + "  " + styles.Dim.Render(
		fmt.Sprintf("danger %d · explored %d/%d · chests %d/%d · shrines %d/%d",
			summary.Danger, summary.Visited, summary.Total,
			summary.ChestsCleared, summary.Chests, summary.ShrinesCleared, summary.Shrines))

	tabs := renderMapTabs(o.filter)
	search := o.searchLine()

	grid := renderExpeditionGrid(exp, o.cursor, o.zoom, o.filter, strings.ToLower(strings.TrimSpace(o.search.Value())))
	gridBlock := padBlock(strings.Join(grid, "\n"), gridW, bodyH)

	body := gridBlock
	if detailW > 10 {
		detail := padBlock(m.renderMapDetails(detailW, bodyH), detailW, bodyH)
		body = lipgloss.JoinHorizontal(lipgloss.Top, gridBlock, styles.Dim.Render("│"), detail)
	}

	message := o.message
	if o.showLegend {
		message = styles.Dim.Render(truncateText(ui.MapLegend(), innerW))
	}
	if message == "" {
		message = styles.Dim.Render(truncateText(fmt.Sprintf(
			"%s move · Enter travel · / search · [ ] filter · +/- zoom",
			ui.ActiveGlyphs.ArrowLeft+ui.ActiveGlyphs.ArrowRight), innerW))
	}
	footer := styles.Dim.Render(truncateText("arrows move · Enter travel · / search · [ ] filter · +/- zoom · Esc close · mouse click/wheel", innerW))

	availW, _ := renderArea(m.width, m.height)
	content := strings.Join([]string{
		truncateText(header, innerW),
		truncateText(tabs, innerW),
		search,
		body,
		message,
		footer,
	}, "\n")
	return styles.OverlayPanel.Width(availW).Height(innerH).Render(content)
}

func (o mapOverlay) searchLine() string {
	if o.searching {
		return o.search.View()
	}
	if o.search.Value() != "" {
		return styles.Dim.Render("/ " + o.search.Value())
	}
	return styles.Dim.Render("/ search")
}

func renderMapTabs(active int) string {
	parts := make([]string, 0, mapFilterCount)
	for i, name := range mapFilterNames {
		if i == active {
			parts = append(parts, styles.SelectedTab.Render(name))
		} else {
			parts = append(parts, styles.Dim.Render(name))
		}
	}
	return strings.Join(parts, "  ")
}

func (m model) renderMapDetails(width, height int) string {
	o := m.mapOverlay
	exp := m.state.Expedition
	node := exp.Nodes[o.cursor]
	if node == nil {
		return styles.Dim.Render("Select a room.")
	}

	loc := engine.GetLocation(node.Location)
	state := "Unknown"
	switch {
	case node.Pending:
		state = "Encounter pending"
	case node.Cleared:
		state = "Cleared"
	case node.Visited:
		state = "Visited"
	}

	lines := []string{
		styles.Title.Render(truncateText(node.Name, width)),
		styles.Dim.Render(fmt.Sprintf("%s · %s", strings.ToUpper(node.Kind), loc.Name)),
		fmt.Sprintf("Danger %s", strings.Repeat(ui.ActiveGlyphs.Waypoint, engine.NodeDanger(m.state, node))),
		styles.Dim.Render(state),
	}
	if enemy, ok := engine.Enemies[node.Enemy]; ok {
		lines = append(lines, styles.Dim.Render(fmt.Sprintf("Enemy: %s (HP %d, ATK %d-%d)", enemy.Name, enemy.HP, enemy.AttackMin, enemy.AttackMax)))
	}
	if node.Gold > 0 || len(node.Loot) > 0 {
		lines = append(lines, styles.Dim.Render(fmt.Sprintf("Cache: %d gold, %d items", node.Gold, len(node.Loot))))
	}

	lines = append(lines, "", styles.Title.Render("Exits"))
	cur := exp.Nodes[exp.Current]
	for _, link := range node.Links {
		next := exp.Nodes[link]
		if next == nil {
			continue
		}
		dir := mapDirection(node, next)
		mark := "?"
		if next.Visited {
			mark = ui.NodeGlyph(next.Kind)
		}
		lines = append(lines, fmt.Sprintf("%s %s %s", dir, mark, next.Name))
	}

	lines = append(lines, "")
	switch {
	case node.ID == exp.Current:
		lines = append(lines, styles.Dim.Render("You are here."))
	case linked(cur, node.ID):
		lines = append(lines, styles.Success.Render("[Enter] Travel"))
	default:
		lines = append(lines, styles.Dim.Render("Not adjacent. Move along the corridors."))
	}

	for len(lines) < height {
		lines = append(lines, "")
	}
	if len(lines) > height {
		lines = lines[:height]
	}
	return strings.Join(lines, "\n")
}

func mapDirection(from, to *engine.MapNode) string {
	switch {
	case to.Y < from.Y:
		return "N"
	case to.Y > from.Y:
		return "S"
	case to.X < from.X:
		return "W"
	default:
		return "E"
	}
}

// ================================
// Input
// ================================

func (m *model) openMapOverlay() {
	if m.state.Expedition == nil {
		m.addLines(styles.Dim.Render("No expedition yet. Use 'explore' to begin."))
		return
	}
	m.overlay = overlayMap
	m.mapOverlay.open(m.state.Expedition)
}

func (m model) updateMapOverlay(msg tea.Msg) (tea.Model, tea.Cmd) {
	o := &m.mapOverlay
	exp := m.state.Expedition
	if exp == nil {
		m.overlay = overlayNone
		return m, nil
	}

	if o.searching {
		if key, ok := msg.(tea.KeyPressMsg); ok {
			switch key.String() {
			case "esc":
				o.search.SetValue("")
				o.searching = false
				o.search.Blur()
				return m, nil
			case "enter":
				o.searching = false
				o.search.Blur()
				return m, nil
			}
		}
		var cmd tea.Cmd
		o.search, cmd = o.search.Update(msg)
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc", "q":
			m.overlay = overlayNone
		case "up", "k":
			o.move(exp, 0, -1)
		case "down", "j":
			o.move(exp, 0, 1)
		case "left", "h":
			o.move(exp, -1, 0)
		case "right", "l":
			o.move(exp, 1, 0)
		case "enter":
			m.mapTravel()
		case "/":
			o.searching = true
			o.search.Focus()
		case "[", "]":
			if msg.String() == "]" {
				o.filter = (o.filter + 1) % mapFilterCount
			} else {
				o.filter = (o.filter + mapFilterCount - 1) % mapFilterCount
			}
			o.ensureMatch(exp)
		case "+", "=":
			o.zoom = min(3, o.zoom+1)
		case "-":
			o.zoom = max(1, o.zoom-1)
		case "g":
			o.showLegend = !o.showLegend
		}

	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			o.zoom = max(1, o.zoom-1)
		case tea.MouseWheelDown:
			o.zoom = min(3, o.zoom+1)
		default:
			return m, nil
		}

	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft {
			m.mapClick(msg.X, msg.Y)
		}
	}
	return m, nil
}

func (o *mapOverlay) move(exp *engine.Expedition, dx, dy int) {
	cur := exp.Nodes[o.cursor]
	if cur == nil {
		o.cursor = exp.Current
		return
	}

	best := ""
	bestScore := 1 << 30
	for _, link := range cur.Links {
		next := exp.Nodes[link]
		if next == nil || !directionMatches(cur, next, dx, dy) {
			continue
		}
		if score := abs(next.X-cur.X) + abs(next.Y-cur.Y); score < bestScore {
			bestScore = score
			best = link
		}
	}

	// Fall back to the nearest room in that direction for inspection.
	if best == "" {
		for id, next := range exp.Nodes {
			if id == o.cursor || !directionMatches(cur, next, dx, dy) {
				continue
			}
			score := abs(next.X-cur.X) + abs(next.Y-cur.Y)
			if score < bestScore || (score == bestScore && id < best) {
				bestScore = score
				best = id
			}
		}
	}
	if best != "" {
		if o.cursor != best {
			o.pendingTravel = ""
		}
		o.cursor = best
	}
}

func directionMatches(from, to *engine.MapNode, dx, dy int) bool {
	if dx != 0 {
		return (to.X-from.X)*dx > 0
	}
	if dy != 0 {
		return (to.Y-from.Y)*dy > 0
	}
	return false
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (o *mapOverlay) ensureMatch(exp *engine.Expedition) {
	query := strings.ToLower(strings.TrimSpace(o.search.Value()))
	if node := exp.Nodes[o.cursor]; node != nil && mapNodeMatches(node, o.filter, query) {
		return
	}
	from := exp.Nodes[o.cursor]
	best := ""
	bestScore := 1 << 30
	for id, node := range exp.Nodes {
		if !mapNodeMatches(node, o.filter, query) {
			continue
		}
		score := 0
		if from != nil {
			score = abs(node.X-from.X) + abs(node.Y-from.Y)
		}
		if score < bestScore || (score == bestScore && id < best) {
			bestScore = score
			best = id
		}
	}
	if best != "" {
		if o.cursor != best {
			o.pendingTravel = ""
		}
		o.cursor = best
	}
}

func (m *model) mapTravel() {
	o := &m.mapOverlay
	exp := m.state.Expedition
	if exp == nil {
		m.overlay = overlayNone
		return
	}
	if o.cursor == exp.Current {
		o.message = styles.Dim.Render("You are already here.")
		return
	}

	node := exp.Nodes[o.cursor]
	if node != nil && engine.NodeDanger(m.state, node) >= 4 && o.pendingTravel != o.cursor {
		o.pendingTravel = o.cursor
		o.message = styles.Warn.Render("Danger! Press Enter again to enter " + node.Name + ".")
		return
	}
	o.pendingTravel = ""

	events, err := engine.TravelNode(m.state, o.cursor, m.rng)
	if err != nil {
		o.message = styles.Error.Render(err.Error())
		return
	}
	for _, e := range events {
		m.addEvent(e)
	}
	if m.store != nil {
		if saveErr := m.store.Save(m.state); saveErr != nil {
			o.message = styles.Error.Render("Auto-save failed: " + saveErr.Error())
			return
		}
	}

	if m.state.Encounter != nil || m.state.Expedition == nil {
		m.overlay = overlayNone
		return
	}
	o.cursor = m.state.Expedition.Current
	o.message = styles.Success.Render("Moved.")
}

func (m *model) mapClick(x, y int) {
	o := &m.mapOverlay
	exp := m.state.Expedition
	if exp == nil {
		return
	}

	originX := outerMarginLeft + 1 + 1 // border + padding
	originY := outerMarginTop + 1 + 3  // border + header/tabs/search

	innerW, innerH := m.inventoryPanelSize()
	gridW, _, bodyH := mapBodySize(innerW, innerH)
	relX, relY := x-originX, y-originY
	if relX < 0 || relX >= gridW || relY < 0 || relY >= bodyH {
		return
	}
	rows := engine.ExpeditionMap(exp)
	col := relX / (o.zoom + 1)
	if relY >= len(rows) || col >= len(rows[relY]) {
		return
	}
	node := rows[relY][col]
	if node == nil || (node.ID != exp.Current && !node.Visited && !engine.VisibleNodes(exp)[node.ID]) {
		return
	}
	o.cursor = node.ID
	if o.lastClick == node.ID {
		m.mapTravel()
		o.lastClick = ""
		return
	}
	o.lastClick = node.ID
}

func padBlock(s string, width, height int) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = padRightDisplay(truncateText(lines[i], width), width)
	}
	for len(lines) < height {
		lines = append(lines, strings.Repeat(" ", width))
	}
	if len(lines) > height {
		lines = lines[:height]
	}
	return strings.Join(lines, "\n")
}

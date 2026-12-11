// Package tui implements the full-screen terminal UI.
package tui

import (
	"sort"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/divijg19/Grimoire/internal/engine"
	"github.com/divijg19/Grimoire/internal/ports"
	"github.com/divijg19/Grimoire/internal/ui"
)

// App is the full-screen TUI frontend.
type App struct {
	state *engine.State
	store ports.Store
	rng   ports.RNG
	dev   bool
}

// NewApp creates a TUI app bound to the given state, store and RNG.
func NewApp(state *engine.State, store ports.Store, rng ports.RNG, dev bool) *App {
	return &App{state: state, store: store, rng: rng, dev: dev}
}

// Run starts the Bubble Tea program.
func (a *App) Run() error {
	m := newModel(a.state, a.store, a.rng)
	m.dev = a.dev
	p := tea.NewProgram(m)
	_, err := p.Run()
	return err
}

type sidePanel int

const (
	panelPack sidePanel = iota
	panelShop
	panelQuest
	panelArcana
)

type overlayKind int

const (
	overlayNone overlayKind = iota
	overlayInventory
	overlaySkillTree
	overlayPicker
	overlayMap
)

type focusArea int

const (
	focusInput focusArea = iota
	focusLog
	focusRail
)

type model struct {
	state *engine.State
	store ports.Store
	rng   ports.RNG

	input             textinput.Model
	viewport          viewport.Model
	logs              []LogEntry
	logFilter         LogFilter
	logFollow         bool
	history           []string
	historyPos        int
	panel             sidePanel
	overlay           overlayKind
	inventory         inventoryOverlay
	skillTree         skillTreeOverlay
	picker            pickerOverlay
	mapOverlay        mapOverlay
	focus             focusArea
	combatCursor      int
	combatMenu        combatMenu
	combatSkillCursor int
	packCursor        int
	packOffset        int
	packRows          int
	packLastClick     int

	width  int
	height int

	dev      bool
	quitting bool
}

func newModel(state *engine.State, store ports.Store, rng ports.RNG) model {
	input := textinput.New()
	input.Placeholder = promptPlaceholder
	input.Focus()
	input.Prompt = "❯ "
	input.CharLimit = 256

	vp := viewport.New()
	vp.SetContent("")

	m := model{
		state:         state,
		store:         store,
		rng:           rng,
		input:         input,
		viewport:      vp,
		historyPos:    -1,
		inventory:     newInventoryOverlay(),
		skillTree:     newSkillTreeOverlay(),
		picker:        newPickerOverlay(),
		mapOverlay:    newMapOverlay(),
		logFollow:     true,
		packLastClick: -1,
	}
	m.addLines(
		welcomeLine,
		introLine,
	)
	return m
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.layout()
		return m, nil

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			if m.store != nil {
				_ = m.store.Save(m.state)
			}
			m.quitting = true
			return m, tea.Quit
		}
		if m.overlay != overlayNone {
			switch m.overlay {
			case overlaySkillTree:
				return m.updateSkillTree(msg)
			case overlayPicker:
				return m.updatePicker(msg)
			case overlayMap:
				return m.updateMapOverlay(msg)
			default:
				return m.updateInventory(msg)
			}
		}
		if m.state.Encounter != nil {
			return m.updateCombat(msg)
		}
		switch msg.String() {
		case "pgup":
			m.viewport.HalfPageUp()
			m.logFollow = m.viewport.AtBottom()
			return m, nil

		case "pgdown":
			m.viewport.HalfPageDown()
			m.logFollow = m.viewport.AtBottom()
			return m, nil

		case "home":
			m.viewport.GotoTop()
			m.logFollow = false
			return m, nil

		case "end":
			m.viewport.GotoBottom()
			m.logFollow = true
			return m, nil

		case "ctrl+k":
			m.viewport.ScrollUp(1)
			m.logFollow = m.viewport.AtBottom()
			return m, nil

		case "ctrl+j":
			m.viewport.ScrollDown(1)
			m.logFollow = m.viewport.AtBottom()
			return m, nil

		case "ctrl+f":
			m.cycleLogFilter()
			return m, nil

		case "tab":
			m.cycleFocus(1)
			return m, nil

		case "shift+tab":
			m.cycleFocus(-1)
			return m, nil

		case "esc":
			if m.focus != focusInput {
				m.setFocus(focusInput)
				return m, nil
			}
			m.panel = panelPack
			return m, nil

		case "up":
			switch m.focus {
			case focusLog:
				m.viewport.ScrollUp(1)
				m.logFollow = m.viewport.AtBottom()
			case focusRail:
				m.movePack(-1)
			default:
				m.historyUp()
			}
			return m, nil

		case "down":
			switch m.focus {
			case focusLog:
				m.viewport.ScrollDown(1)
				m.logFollow = m.viewport.AtBottom()
			case focusRail:
				m.movePack(1)
			default:
				m.historyDown()
			}
			return m, nil

		case "enter":
			if m.focus == focusRail {
				m.openInventoryFromRail()
				return m, nil
			}
			if m.focus != focusInput {
				return m, nil
			}
			line := strings.TrimSpace(m.input.Value())
			if line == "" {
				return m, nil
			}

			m.history = append(m.history, line)
			m.historyPos = -1
			m.addLines(styles.Prompt.Render("❯ ") + line)
			m.input.SetValue("")

			if m.execute(line) {
				m.quitting = true
				return m, tea.Quit
			}
			m.layout()
			return m, nil
		}

	case tea.MouseWheelMsg:
		if m.overlay != overlayNone {
			switch m.overlay {
			case overlaySkillTree:
				return m.updateSkillTree(msg)
			case overlayPicker:
				return m.updatePicker(msg)
			case overlayMap:
				return m.updateMapOverlay(msg)
			default:
				return m.updateInventory(msg)
			}
		}
		if m.state.Encounter != nil {
			return m.updateCombat(msg)
		}
		switch msg.Button {
		case tea.MouseWheelUp:
			m.viewport.ScrollUp(wheelScrollLines)
			m.logFollow = m.viewport.AtBottom()
			return m, nil
		case tea.MouseWheelDown:
			m.viewport.ScrollDown(wheelScrollLines)
			m.logFollow = m.viewport.AtBottom()
			return m, nil
		default:
			return m, nil
		}

	case tea.MouseClickMsg:
		if m.overlay != overlayNone {
			switch m.overlay {
			case overlaySkillTree:
				return m.updateSkillTree(msg)
			case overlayPicker:
				return m.updatePicker(msg)
			case overlayMap:
				return m.updateMapOverlay(msg)
			default:
				return m.updateInventory(msg)
			}
		}
		if m.state.Encounter != nil {
			return m.updateCombat(msg)
		}
		m.handleMouseClick(msg)
		return m, nil
	}

	if m.focus != focusInput {
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *model) execute(line string) bool {
	parts := ui.SplitArgs(line)
	if len(parts) == 0 {
		return false
	}

	cmd := parts[0]
	args := parts[1:]

	switch cmd {
	case "help", "?":
		m.addLines(helpLines(m.dev, ui.NameArg(args))...)
		return false

	case "status":
		m.addLines("Status refreshed.")
		return false

	case "explore":
		events, err := engine.Explore(m.state, m.rng)
		m.handle(events, err)
		return false

	case "hunt":
		extra, ok := m.intArg(args, 0, "hunt expects an integer extra_sp")
		if !ok {
			return false
		}
		events, err := engine.Hunt(m.state, extra, m.rng)
		m.handle(events, err)
		return false

	case "rest":
		sp, ok := m.intArg(args, 1, "rest expects an integer sp amount")
		if !ok {
			return false
		}
		events, err := engine.Rest(m.state, sp)
		m.handle(events, err)
		return false

	case "use":
		if len(args) == 0 {
			m.openPickerFor("use")
			return false
		}
		events, err := engine.UseItem(m.state, ui.NameArg(args), m.rng)
		m.handle(events, err)
		return false

	case "travel":
		if len(args) == 0 {
			m.openPickerFor("travel")
			return false
		}
		var (
			events engine.Events
			err    error
		)
		if m.state.Expedition != nil {
			events, err = engine.TravelNode(m.state, ui.NameArg(args), m.rng)
		} else {
			events, err = engine.Travel(m.state, ui.NameArg(args))
		}
		m.handle(events, err)
		return false

	case "shop":
		if engine.ShopStock(m.state) == nil {
			m.addLines(styles.Warn.Render("There is no shop here."))
			return false
		}
		m.openPickerFor("buy")
		return false

	case "buy":
		if len(args) == 0 {
			m.openPickerFor("buy")
			return false
		}
		events, err := engine.BuyItem(m.state, ui.NameArg(args))
		m.handle(events, err)
		return false

	case "sell":
		if len(args) == 0 {
			m.openPickerFor("sell")
			return false
		}
		events, err := engine.SellItem(m.state, ui.NameArg(args))
		m.handle(events, err)
		return false

	case "inn":
		events, err := engine.InnRest(m.state)
		m.handle(events, err)
		return false

	case "equip":
		if len(args) == 0 {
			m.openPickerFor("equip")
			return false
		}
		events, err := engine.EquipItem(m.state, ui.NameArg(args))
		m.handle(events, err)
		return false

	case "unequip":
		if len(args) == 0 {
			m.openPickerFor("unequip")
			return false
		}
		events, err := engine.UnequipItem(m.state, args[0])
		m.handle(events, err)
		return false

	case "pack", "inventory", "i":
		m.openInventory()
		return false

	case "map", "m":
		m.openMapOverlay()
		return false

	case "skills", "skill", "k":
		if m.state.Encounter != nil {
			m.addLines(styles.Warn.Render("The tree is sealed during an encounter. Use the Skills action instead."))
			return false
		}
		m.openSkillTree()
		return false

	case "unlock", "learn":
		if len(args) == 0 {
			m.addError("usage: unlock <skill_id>")
			return false
		}
		events, err := engine.UnlockSkill(m.state, args[0])
		m.handle(events, err)
		return false

	case "mastery":
		if len(args) == 0 {
			m.addError("usage: mastery <skill_id>")
			return false
		}
		events, err := engine.UpgradeMastery(m.state, args[0])
		m.handle(events, err)
		return false

	case "respec":
		events, err := engine.RespecSkills(m.state)
		m.handle(events, err)
		return false

	case "quest":
		m.panel = panelQuest
		m.addLines(styles.Dim.Render("Bounty shown in the side panel."))
		return false

	case "theme":
		m.handleThemeCommand(args)
		return false

	case "arcana":
		m.toggleDev()
		return false

	case "lock":
		m.dev = false
		m.panel = panelPack
		m.addLines(styles.Dim.Render("The Arcane Console closes."))
		return false

	case "set":
		if !m.requireDev() {
			return false
		}
		if len(args) < 2 {
			m.addError("usage: set <path> <value>")
			return false
		}
		if err := engine.DevSet(m.state, args[0], strings.Join(args[1:], " ")); err != nil {
			m.addError(err.Error())
			return false
		}
		m.addLines(styles.Success.Render("Set " + args[0] + "."))
		m.autoSave()
		return false

	case "grant":
		if !m.requireDev() {
			return false
		}
		if len(args) == 0 {
			m.addError("usage: grant <item_id> [qty]")
			return false
		}
		qty, ok := m.intArg(args[1:], 1, "grant expects an integer qty")
		if !ok {
			return false
		}
		events, err := engine.DevGrant(m.state, args[0], qty)
		m.handle(events, err)
		return false

	case "spawn":
		if !m.requireDev() {
			return false
		}
		if len(args) == 0 {
			m.addError("usage: spawn <enemy_id>")
			return false
		}
		events, err := engine.DevSpawn(m.state, args[0], m.rng)
		m.handle(events, err)
		return false

	case "heal":
		if !m.requireDev() {
			return false
		}
		m.handle(engine.DevHeal(m.state), nil)
		return false

	case "xp":
		if !m.requireDev() {
			return false
		}
		n, ok := m.intArg(args, 1, "xp expects an integer amount")
		if !ok {
			return false
		}
		m.handle(engine.DevXP(m.state, n), nil)
		return false

	case "gold":
		if !m.requireDev() {
			return false
		}
		n, ok := m.intArg(args, 1, "gold expects an integer amount")
		if !ok {
			return false
		}
		m.handle(engine.DevGold(m.state, n), nil)
		return false

	case "save":
		if err := m.store.Save(m.state); err != nil {
			m.addError("save failed: " + err.Error())
			return false
		}
		m.addLines(styles.Success.Render("Game saved."))
		return false

	case "exit", "quit":
		if err := m.store.Save(m.state); err != nil {
			m.addError("save failed on exit: " + err.Error())
		} else {
			m.addLines(styles.Success.Render("Game saved. Goodbye."))
		}
		return true

	default:
		m.addError("unknown command. Type 'help'.")
		return false
	}
}

func (m *model) intArg(args []string, fallback int, message string) (int, bool) {
	if len(args) == 0 {
		return fallback, true
	}
	n, err := strconv.Atoi(args[0])
	if err != nil {
		m.addError(message)
		return 0, false
	}
	return n, true
}

func (m *model) requireDev() bool {
	if m.dev {
		return true
	}
	m.addLines(styles.Warn.Render("The Arcane Console is sealed. Type 'arcana' first."))
	return false
}

func (m *model) handleThemeCommand(args []string) {
	name := ""
	if len(args) > 0 {
		name = args[0]
	} else {
		names := ThemeNames()
		for i, n := range names {
			if n == CurrentTheme() {
				name = names[(i+1)%len(names)]
				break
			}
		}
	}
	if name == "" {
		name = "grimoire"
	}
	if err := SetTheme(name); err != nil {
		m.addError(err.Error())
		return
	}
	m.addLines(styles.Success.Render("Theme: " + CurrentTheme()))
}

func (m *model) toggleDev() {
	if m.dev {
		m.dev = false
		m.panel = panelPack
		m.addLines(styles.Dim.Render("The Arcane Console closes."))
		return
	}
	m.dev = true
	m.panel = panelArcana
	m.addLines(styles.Success.Render("The sealed pages open. The Arcane Console is yours."))
}

func (m *model) autoSave() {
	if m.store == nil {
		return
	}
	if err := m.store.Save(m.state); err != nil {
		m.addError("auto-save failed: " + err.Error())
	}
}

func (m *model) handle(events engine.Events, err error) {
	if err != nil {
		m.addError(err.Error())
		return
	}

	if len(events) == 0 {
		m.addLines(styles.Dim.Render("No events."))
	}

	for _, ev := range events {
		m.addEvent(ev)
	}

	if m.store != nil {
		if saveErr := m.store.Save(m.state); saveErr != nil {
			m.addError("auto-save failed: " + saveErr.Error())
		}
	}
}

func (m *model) addError(message string) {
	m.addEntry(LogEntry{Kind: LogError, Text: styles.Error.Render("Error: " + message)})
}

func (m *model) addEvent(e engine.Event) {
	m.addEntry(LogEntry{Kind: eventKind(e), Text: formatEvent(e)})
}

func (m *model) addLines(lines ...string) {
	for _, line := range lines {
		m.addEntry(LogEntry{Kind: LogSystem, Text: line})
	}
}

func (m *model) addEntry(entry LogEntry) {
	m.logs = append(m.logs, entry)
	if len(m.logs) > 300 {
		m.logs = m.logs[len(m.logs)-300:]
	}
	m.refreshViewportContent()
	if m.logFollow {
		m.viewport.GotoBottom()
	}
}

func (m *model) visibleLogLines() []string {
	out := make([]string, 0, len(m.logs))
	for _, e := range m.logs {
		if m.logFilter.matches(e.Kind) {
			out = append(out, e.Text)
		}
	}
	return out
}

func (m *model) refreshViewportContent() {
	lines := m.visibleLogLines()
	if m.viewport.Width() <= 0 {
		m.viewport.SetContent(strings.Join(lines, "\n"))
		return
	}
	m.viewport.SetContent(wrapLogLines(lines, m.viewport.Width()))
}

func (m *model) cycleLogFilter() {
	m.logFilter = (m.logFilter + 1) % logFilterCount
	m.logFollow = true
	m.refreshViewportContent()
	m.viewport.GotoBottom()
}

func (m model) logTitle() string {
	title := eventLogTitle + " · " + logFilterNames[m.logFilter]
	if !m.logFollow {
		title += " · paused ↓"
	}
	return styles.Title.Render(title)
}

func (m *model) setFocus(f focusArea) {
	m.focus = f
	if f == focusInput {
		m.input.Focus()
	} else {
		m.input.Blur()
	}
}

func (m model) focusTargets() []focusArea {
	if m.width > 0 && m.height > 0 {
		availW, _ := renderArea(m.width, m.height)
		_, _, _, wide := m.columns(availW)
		if !wide && availW < 80 {
			return []focusArea{focusInput, focusLog}
		}
	}
	if m.panel == panelPack {
		return []focusArea{focusInput, focusLog, focusRail}
	}
	return []focusArea{focusInput, focusLog}
}

func (m *model) cycleFocus(delta int) {
	targets := m.focusTargets()
	if len(targets) == 0 {
		return
	}
	idx := 0
	for i, target := range targets {
		if target == m.focus {
			idx = i
			break
		}
	}
	idx = (idx + delta + len(targets)) % len(targets)
	m.setFocus(targets[idx])
}

func (m *model) historyUp() {
	if len(m.history) == 0 {
		return
	}
	if m.historyPos < 0 {
		m.historyPos = len(m.history) - 1
	} else if m.historyPos > 0 {
		m.historyPos--
	}
	m.input.SetValue(m.history[m.historyPos])
	m.input.CursorEnd()
}

func (m *model) historyDown() {
	if len(m.history) == 0 || m.historyPos < 0 {
		return
	}
	if m.historyPos < len(m.history)-1 {
		m.historyPos++
		m.input.SetValue(m.history[m.historyPos])
	} else {
		m.historyPos = -1
		m.input.SetValue("")
	}
	m.input.CursorEnd()
}

func (m model) packItemIDs() []string {
	ids := make([]string, 0, len(m.state.Player.Inventory))
	for id := range m.state.Player.Inventory {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (m *model) movePack(delta int) {
	ids := m.packItemIDs()
	if len(ids) == 0 {
		m.packCursor, m.packOffset = 0, 0
		return
	}
	m.packCursor = min(max(m.packCursor+delta, 0), len(ids)-1)
	rows := max(1, m.packRows)
	if m.packCursor < m.packOffset {
		m.packOffset = m.packCursor
	}
	if m.packCursor >= m.packOffset+rows {
		m.packOffset = m.packCursor - rows + 1
	}
}

func (m *model) openInventoryFromRail() {
	ids := m.packItemIDs()
	m.openInventory()
	if len(ids) == 0 {
		return
	}
	id := ids[min(m.packCursor, len(ids)-1)]
	m.inventory.focusItem(m.state, id)
	rows := m.inventoryBodyHeight()
	if m.inventory.cursor >= rows {
		m.inventory.offset = m.inventory.cursor - rows + 1
	}
}

func (m *model) handleMouseClick(msg tea.MouseClickMsg) {
	if msg.Button != tea.MouseLeft {
		return
	}
	if m.width == 0 || m.height == 0 {
		return
	}

	availW, availH := renderArea(m.width, m.height)
	leftOuter, centerOuter, _, wide := m.columns(availW)
	compact := !wide && availW < 80

	railStart := outerMarginLeft + leftOuter
	inputLeft := outerMarginLeft
	inputWidth := leftOuter
	switch {
	case wide:
		railStart = outerMarginLeft + leftOuter + wideGapCols + centerOuter + wideGapCols
		inputLeft = outerMarginLeft + leftOuter + wideGapCols
		inputWidth = centerOuter
	case compact:
		inputWidth = availW
	}

	if !compact && msg.X >= railStart {
		if m.panel != panelPack {
			return
		}
		m.setFocus(focusRail)
		top := outerMarginTop + 1 + 5 // border + pack header lines
		ids := m.packItemIDs()
		index := m.packOffset + (msg.Y - top)
		if index < 0 || index >= len(ids) {
			return
		}
		if m.packLastClick == index {
			m.packCursor = index
			m.openInventoryFromRail()
			m.packLastClick = -1
			return
		}
		m.packCursor = index
		m.packLastClick = index
		return
	}

	footerH := lipgloss.Height(renderFooter(availW))
	inputH := lipgloss.Height(renderInputPanel(inputWidth, m.input.Value(), false))
	if msg.Y >= availH-footerH-inputH && msg.X >= inputLeft {
		m.setFocus(focusInput)
		return
	}
	if msg.X >= inputLeft {
		m.setFocus(focusLog)
	}
}

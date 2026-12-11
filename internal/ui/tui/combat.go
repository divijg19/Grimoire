package tui

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/divijg19/Grimoire/internal/engine"
)

var combatActionNames = []string{"Attack", "Skills", "Items", "Defend", "Flee"}

type combatMenu int

const (
	combatMain combatMenu = iota
	combatSkillMenu
)

func availableCombatSkills(state *engine.State) []engine.Skill {
	out := make([]engine.Skill, 0)
	for id, prog := range state.Player.Skills {
		skill, ok := engine.Skills[id]
		if ok && prog.Rank > 0 && skill.Kind == engine.SkillActive {
			out = append(out, skill)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (m model) renderCombatScreen() string {
	enc := m.state.Encounter
	if enc == nil {
		return ""
	}

	availW, availH := renderArea(m.width, m.height)
	innerW := max(1, availW-styles.OverlayPanel.GetHorizontalFrameSize())
	innerH := max(1, availH-styles.OverlayPanel.GetVerticalFrameSize())

	enemyName := enc.EnemyName
	if enemyName == "" {
		enemyName = prettyID(enc.EnemyID)
	}

	header := []string{
		styles.Title.Render(fmt.Sprintf("%s · Round %d", enemyName, enc.Round)),
		truncateText(fmt.Sprintf("HP %s %d/%d", ratioBar(enc.EnemyHP, enc.EnemyMaxHP, 20), enc.EnemyHP, enc.EnemyMaxHP), innerW),
		truncateText(styles.Warn.Render(intentText(enc.Intent)), innerW),
		truncateText(statusChips("Enemy", enc.EnemyStatus), innerW),
		styles.Dim.Render(strings.Repeat("─", innerW)),
	}

	logRows := max(1, innerH-10)
	logLines := m.combatLogTail(innerW, logRows)

	player := []string{
		styles.Dim.Render(strings.Repeat("─", innerW)),
		truncateText(fmt.Sprintf("HP %s %d/%d   SP %d   XP %d/%d",
			ratioBar(m.state.Player.HP, m.state.Player.MaxHP, 16),
			m.state.Player.HP, m.state.Player.MaxHP,
			m.state.Player.SP,
			m.state.Player.XP, engine.XPToNext(m.state.Player.Level)), innerW),
		truncateText(statusChips("You", enc.PlayerStatus), innerW),
		m.renderCombatActionBar(innerW),
		styles.Dim.Render(truncateText("←→ choose · Enter act · 1–5 quick · i bag · a/d/f shortcuts · mouse click", innerW)),
	}

	lines := make([]string, 0, len(header)+len(logLines)+len(player))
	lines = append(lines, header...)
	lines = append(lines, logLines...)
	lines = append(lines, player...)
	if len(lines) > innerH {
		lines = lines[:innerH]
	}

	return styles.OverlayPanel.Width(availW).Height(innerH).Render(strings.Join(lines, "\n"))
}

func (m model) combatLogTail(width, rows int) []string {
	lines := make([]string, 0, len(m.logs))
	for _, e := range m.logs {
		if e.Kind == LogCombat {
			lines = append(lines, e.Text)
		}
	}
	wrapped := strings.Split(wrapLogLines(lines, width), "\n")
	if len(wrapped) > rows {
		wrapped = wrapped[len(wrapped)-rows:]
	}
	for len(wrapped) < rows {
		wrapped = append(wrapped, "")
	}
	return wrapped
}

func intentText(intent engine.Intent) string {
	if intent.MinDamage > 0 || intent.MaxDamage > 0 {
		return fmt.Sprintf("Intent: %s (%d–%d)", intent.Label, intent.MinDamage, intent.MaxDamage)
	}
	return "Intent: " + intent.Label
}

func statusChips(who string, list []engine.StatusInstance) string {
	if len(list) == 0 {
		return styles.Dim.Render(who + ": no effects")
	}
	parts := make([]string, 0, len(list))
	for _, s := range list {
		parts = append(parts, fmt.Sprintf("%s x%d (%dt)", prettyID(s.ID), s.Stacks, s.Turns))
	}
	return who + ": " + strings.Join(parts, "  ")
}

func (m model) renderCombatActionBar(width int) string {
	if m.combatMenu == combatSkillMenu {
		return m.renderCombatSkills(width)
	}
	return m.renderCombatActions(width)
}

func (m model) renderCombatSkills(width int) string {
	skills := availableCombatSkills(m.state)
	if len(skills) == 0 {
		return styles.Dim.Render("No active skills unlocked.")
	}
	parts := make([]string, 0, len(skills))
	for i, skill := range skills {
		prog := m.state.Player.Skills[skill.ID]
		cd := 0
		if m.state.Encounter != nil {
			cd = m.state.Encounter.Cooldowns[skill.ID]
		}
		label := fmt.Sprintf("%d %s %dSP", i+1, skill.Name, skill.Cost)
		if cd > 0 {
			label += fmt.Sprintf(" cd%d", cd)
		}
		if prog.Mastery > 0 {
			label += fmt.Sprintf(" m%d", prog.Mastery)
		}
		if i == m.combatSkillCursor {
			parts = append(parts, styles.SelectedRow.Render(label))
		} else {
			parts = append(parts, styles.Dim.Render(label))
		}
	}
	return truncateText(strings.Join(parts, "  "), width)
}

func (m model) renderCombatActions(width int) string {
	parts := make([]string, 0, len(combatActionNames))
	for i, name := range combatActionNames {
		label := fmt.Sprintf("%d %s", i+1, name)
		if i == m.combatCursor {
			parts = append(parts, styles.SelectedRow.Render(label))
		} else {
			parts = append(parts, styles.Dim.Render(label))
		}
	}
	return truncateText(strings.Join(parts, "  "), width)
}

func combatActionAt(x int) int {
	pos := 0
	for i, name := range combatActionNames {
		label := fmt.Sprintf("%d %s", i+1, name)
		w := lipgloss.Width(label)
		if x >= pos && x < pos+w {
			return i
		}
		pos += w + 2
	}
	return -1
}

func (m model) updateCombat(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.combatMenu == combatSkillMenu {
		return m.updateCombatSkills(msg)
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "left", "h":
			m.combatCursor = (m.combatCursor + len(combatActionNames) - 1) % len(combatActionNames)
		case "right", "l":
			m.combatCursor = (m.combatCursor + 1) % len(combatActionNames)
		case "enter":
			m.activateCombatAction()
		case "1", "2", "3", "4", "5":
			m.combatCursor = int(msg.String()[0] - '1')
			m.activateCombatAction()
		case "a":
			m.combatCursor = 0
			m.activateCombatAction()
		case "d":
			m.combatCursor = 3
			m.activateCombatAction()
		case "f":
			m.combatCursor = 4
			m.activateCombatAction()
		case "i":
			m.openInventory()
		}

	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			m.combatCursor = (m.combatCursor + len(combatActionNames) - 1) % len(combatActionNames)
		case tea.MouseWheelDown:
			m.combatCursor = (m.combatCursor + 1) % len(combatActionNames)
		default:
			return m, nil
		}

	case tea.MouseClickMsg:
		if msg.Button != tea.MouseLeft {
			return m, nil
		}
		_, availH := renderArea(m.width, m.height)
		innerH := max(1, availH-styles.OverlayPanel.GetVerticalFrameSize())
		actionY := outerMarginTop + 1 + innerH - 2
		if msg.Y != actionY {
			return m, nil
		}
		if idx := combatActionAt(msg.X - (outerMarginLeft + 1 + 1)); idx >= 0 {
			m.combatCursor = idx
			m.activateCombatAction()
		}
	}
	return m, nil
}

func (m model) updateCombatSkills(msg tea.Msg) (tea.Model, tea.Cmd) {
	skills := availableCombatSkills(m.state)
	if len(skills) == 0 {
		m.combatMenu = combatMain
		return m, nil
	}

	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc", "q":
			m.combatMenu = combatMain
		case "left", "h":
			m.combatSkillCursor = (m.combatSkillCursor + len(skills) - 1) % len(skills)
		case "right", "l":
			m.combatSkillCursor = (m.combatSkillCursor + 1) % len(skills)
		case "enter":
			m.castCombatSkill(skills[m.combatSkillCursor].ID)
		case "1", "2", "3", "4", "5", "6", "7", "8", "9":
			idx := int(key.String()[0] - '1')
			if idx < len(skills) {
				m.combatSkillCursor = idx
				m.castCombatSkill(skills[idx].ID)
			}
		}
	}
	return m, nil
}

func (m *model) castCombatSkill(id string) {
	events, err := engine.CombatUseSkill(m.state, id, m.rng)
	m.handle(events, err)
	if m.state.Encounter == nil {
		m.combatMenu = combatMain
		m.combatCursor = 0
		m.setFocus(focusInput)
		m.layout()
	}
}

func (m *model) activateCombatAction() {
	switch m.combatCursor {
	case 0:
		m.handle(engine.CombatAttack(m.state, m.rng), nil)
	case 1:
		if len(availableCombatSkills(m.state)) == 0 {
			m.addLines(styles.Dim.Render("No active skills unlocked yet."))
		} else {
			m.combatMenu = combatSkillMenu
			m.combatSkillCursor = 0
		}
	case 2:
		m.openPickerFor("use")
	case 3:
		m.handle(engine.CombatDefend(m.state, m.rng), nil)
	case 4:
		m.handle(engine.CombatFlee(m.state, m.rng), nil)
	}

	if m.state.Encounter == nil {
		m.combatCursor = 0
		m.setFocus(focusInput)
		m.layout()
	}
}

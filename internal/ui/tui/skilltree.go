package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/divijg19/Grimoire/internal/engine"
)

type skillTreeOverlay struct {
	branch      int
	cursor      int
	offset      int
	message     string
	respecArmed bool
	lastClick   int
}

func newSkillTreeOverlay() skillTreeOverlay {
	return skillTreeOverlay{lastClick: -1}
}

func (o *skillTreeOverlay) open() {
	o.cursor = 0
	o.offset = 0
	o.message = ""
	o.respecArmed = false
	o.lastClick = -1
}

func (o skillTreeOverlay) nodes() []engine.Skill {
	branch := engine.SkillBranchOrder[min(max(o.branch, 0), len(engine.SkillBranchOrder)-1)]
	return engine.SkillsByBranch(branch)
}

func (o skillTreeOverlay) selected() (engine.Skill, bool) {
	nodes := o.nodes()
	if len(nodes) == 0 || o.cursor < 0 || o.cursor >= len(nodes) {
		return engine.Skill{}, false
	}
	return nodes[o.cursor], true
}

func (o *skillTreeOverlay) clamp() {
	n := len(o.nodes())
	if n == 0 {
		o.cursor, o.offset = 0, 0
		return
	}
	o.cursor = min(max(o.cursor, 0), n-1)
	if o.offset > o.cursor {
		o.offset = o.cursor
	}
}

func (o *skillTreeOverlay) move(delta, rows int) {
	o.cursor += delta
	o.clamp()
	if rows > 0 {
		if o.cursor < o.offset {
			o.offset = o.cursor
		}
		if o.cursor >= o.offset+rows {
			o.offset = o.cursor - rows + 1
		}
	}
}

func (m model) skillTreePanelSize() (innerW, innerH int) {
	availW, availH := renderArea(m.width, m.height)
	return max(1, availW-styles.OverlayPanel.GetHorizontalFrameSize()),
		max(1, availH-styles.OverlayPanel.GetVerticalFrameSize())
}

func (m model) skillTreeBodyHeight() int {
	_, innerH := m.skillTreePanelSize()
	return max(1, innerH-4) // header, tabs, message, footer
}

func (m model) skillTreeListWidth() int {
	innerW, _ := m.skillTreePanelSize()
	if innerW < 80 {
		return innerW
	}
	detailW := min(42, max(26, innerW/3))
	return max(20, innerW-detailW-1)
}

func (m model) renderSkillTreeOverlay() string {
	o := m.skillTree
	innerW, innerH := m.skillTreePanelSize()
	bodyH := m.skillTreeBodyHeight()
	listW := m.skillTreeListWidth()
	detailW := innerW - listW - 1

	header := styles.Title.Render("Skill Tree") + "  " + styles.Dim.Render(
		fmt.Sprintf("Skill Points %d · Gold %d", m.state.Player.SkillPoints, m.state.Player.Gold))

	tabs := renderSkillTabs(o.branch)
	list := o.renderSkillList(m.state, listW, bodyH)
	body := list
	if detailW > 10 {
		detail := o.renderSkillDetail(m.state, detailW, bodyH)
		body = lipgloss.JoinHorizontal(lipgloss.Top, list, styles.Dim.Render("│"), detail)
	}

	message := o.message
	if message == "" {
		message = styles.Dim.Render("Enter unlock · m mastery · r respec · ←→ branch · Esc close")
	}

	lines := []string{
		truncateText(header, innerW),
		truncateText(tabs, innerW),
		body,
		truncateText(message, innerW),
		truncateText(styles.Dim.Render("↑↓ navigate · Enter rank up · m mastery · r respec"), innerW),
	}

	availW, _ := renderArea(m.width, m.height)
	return styles.OverlayPanel.Width(availW).Height(innerH).Render(strings.Join(lines, "\n"))
}

func renderSkillTabs(active int) string {
	parts := make([]string, 0, len(engine.SkillBranchOrder))
	for i, branch := range engine.SkillBranchOrder {
		if i == active {
			parts = append(parts, styles.SelectedTab.Render(branch))
		} else {
			parts = append(parts, styles.Dim.Render(branch))
		}
	}
	return strings.Join(parts, "  ")
}

func (o skillTreeOverlay) renderSkillList(state *engine.State, width, height int) string {
	nodes := o.nodes()
	lines := make([]string, 0, height)
	rows := max(1, height-1)
	for i := o.offset; i < len(nodes) && len(lines) < rows; i++ {
		skill := nodes[i]
		prog := state.Player.Skills[skill.ID]
		marker := "  "
		if i == o.cursor {
			marker = "▸ "
		}
		kind := map[string]string{
			engine.SkillActive: "A", engine.SkillBuff: "B", engine.SkillPassive: "P",
		}[skill.Kind]
		label := fmt.Sprintf("%s[%s] %-20s %d/%d", marker, kind, skill.Name, prog.Rank, skill.MaxRank)
		if prog.Mastery > 0 {
			label += fmt.Sprintf(" m%d", prog.Mastery)
		}
		label = truncateText(label, width)
		if i == o.cursor {
			label = styles.SelectedRow.Render(padRightDisplay(label, width))
		}
		lines = append(lines, label)
	}
	for len(lines) < height {
		lines = append(lines, "")
	}
	if len(lines) > height {
		lines = lines[:height]
	}
	return strings.Join(lines, "\n")
}

func (o skillTreeOverlay) renderSkillDetail(state *engine.State, width, height int) string {
	skill, ok := o.selected()
	if !ok {
		return styles.Dim.Render("Select a skill.")
	}
	prog := state.Player.Skills[skill.ID]

	lines := []string{
		styles.Title.Render(skill.Name),
		styles.Dim.Render(fmt.Sprintf("%s · %s · tier %d", skill.Branch, skill.Kind, skill.Tier)),
		"",
	}
	effect := lipgloss.NewStyle().Width(width).Render(skill.Description)
	lines = append(lines, strings.Split(effect, "\n")...)
	lines = append(lines,
		"",
		fmt.Sprintf("Rank %d/%d", prog.Rank, skill.MaxRank),
	)
	if skill.Kind == engine.SkillActive {
		lines = append(lines, fmt.Sprintf("Mastery %d/%d", prog.Mastery, skill.MasteryMax))
		lines = append(lines, fmt.Sprintf("Cost %d SP · cooldown %d", skill.Cost, skill.Cooldown))
	}
	if len(skill.Requires) > 0 {
		reqs := make([]string, 0, len(skill.Requires))
		for _, req := range skill.Requires {
			name := engine.Skills[req].Name
			if engine.SkillRank(&state.Player, req) > 0 {
				name += " ✓"
			}
			reqs = append(reqs, name)
		}
		lines = append(lines, styles.Dim.Render("Requires: "+strings.Join(reqs, ", ")))
	}
	lines = append(lines, "", styles.Dim.Render("Enter: unlock/rank · m: mastery"))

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

func (m *model) openSkillTree() {
	m.overlay = overlaySkillTree
	m.skillTree.open()
}

func (m model) updateSkillTree(msg tea.Msg) (tea.Model, tea.Cmd) {
	o := &m.skillTree
	rows := m.skillTreeBodyHeight()

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc", "q":
			m.overlay = overlayNone
		case "up", "k":
			o.move(-1, rows)
			o.respecArmed = false
		case "down", "j":
			o.move(1, rows)
			o.respecArmed = false
		case "left", "h":
			o.branch = (o.branch + len(engine.SkillBranchOrder) - 1) % len(engine.SkillBranchOrder)
			o.cursor, o.offset = 0, 0
			o.respecArmed = false
		case "right", "l":
			o.branch = (o.branch + 1) % len(engine.SkillBranchOrder)
			o.cursor, o.offset = 0, 0
			o.respecArmed = false
		case "enter":
			if skill, ok := o.selected(); ok {
				events, err := engine.UnlockSkill(m.state, skill.ID)
				m.finishSkillAction(events, err, "Ranked up "+skill.Name)
			}
		case "m":
			if skill, ok := o.selected(); ok {
				events, err := engine.UpgradeMastery(m.state, skill.ID)
				m.finishSkillAction(events, err, "Improved mastery of "+skill.Name)
			}
		case "r":
			if o.respecArmed {
				events, err := engine.RespecSkills(m.state)
				m.finishSkillAction(events, err, "Skills reset")
				o.respecArmed = false
			} else {
				o.respecArmed = true
				o.message = styles.Warn.Render(fmt.Sprintf("Press r again to respec for %d gold.", engine.RespecCost(m.state)))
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
		top := outerMarginTop + 1 + 2 // border + header/tabs
		index := o.offset + (msg.Y - top)
		if msg.Y < top || index < 0 || index >= len(o.nodes()) {
			return m, nil
		}
		if o.lastClick == index {
			skill := o.nodes()[index]
			events, err := engine.UnlockSkill(m.state, skill.ID)
			m.finishSkillAction(events, err, "Ranked up "+skill.Name)
			o.lastClick = -1
			return m, nil
		}
		o.cursor = index
		o.lastClick = index
	}
	return m, nil
}

func (m *model) finishSkillAction(events engine.Events, err error, success string) {
	if err != nil {
		m.skillTree.message = styles.Error.Render("Error: " + err.Error())
		return
	}
	for _, e := range events {
		m.addEvent(e)
	}
	if m.store != nil {
		if saveErr := m.store.Save(m.state); saveErr != nil {
			m.skillTree.message = styles.Error.Render("Auto-save failed: " + saveErr.Error())
			return
		}
	}
	m.skillTree.clamp()
	m.skillTree.message = styles.Success.Render(success)
}

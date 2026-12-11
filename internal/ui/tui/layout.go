package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const wideGapCols = 1

func (m *model) layout() {
	if m.width == 0 || m.height == 0 {
		return
	}
	availWidth, availHeight := renderArea(m.width, m.height)
	if availWidth < minContentWidth {
		m.viewport.SetWidth(1)
		m.viewport.SetHeight(1)
		m.refreshViewportContent()
		return
	}

	leftOuter, centerOuter, _, wide := m.columns(availWidth)
	compact := !wide && availWidth < 80
	inputWidth := leftOuter
	switch {
	case wide:
		inputWidth = centerOuter
	case compact:
		inputWidth = availWidth
	}
	inputLineWidth := max(1, inputWidth-styles.InputPanel.GetHorizontalFrameSize())
	m.input.SetWidth(max(1, inputLineWidth-2))

	inputHeight := lipgloss.Height(renderInputPanel(inputWidth, m.input.Value(), m.focus == focusInput))
	footerHeight := lipgloss.Height(renderFooter(availWidth))
	titleHeight := lipgloss.Height(m.logTitle())
	logFrameHeight := styles.LogPanel.GetVerticalFrameSize()

	switch {
	case wide:
		logOuterHeight := availHeight - inputHeight - footerHeight
		logInnerHeight := max(1, logOuterHeight-logFrameHeight-titleHeight)
		m.viewport.SetWidth(max(1, centerOuter-styles.LogPanel.GetHorizontalFrameSize()))
		m.viewport.SetHeight(logInnerHeight)
		m.packRows = max(1, availHeight-footerHeight-styles.InventoryPanel.GetVerticalFrameSize()-5)
	case compact:
		hudHeight := lipgloss.Height(renderHUDPanel(m.state, availWidth))
		logOuterHeight := availHeight - hudHeight - inputHeight - footerHeight
		logInnerHeight := max(1, logOuterHeight-logFrameHeight-titleHeight)
		m.viewport.SetWidth(max(1, availWidth-styles.LogPanel.GetHorizontalFrameSize()))
		m.viewport.SetHeight(logInnerHeight)
		m.packRows = max(1, availHeight-footerHeight-styles.InventoryPanel.GetVerticalFrameSize()-5)
	default:
		hud := renderHUDPanel(m.state, leftOuter)
		hudHeight := lipgloss.Height(hud)
		logOuterHeight := availHeight - hudHeight - inputHeight - footerHeight
		logInnerHeight := max(1, logOuterHeight-logFrameHeight-titleHeight)
		m.viewport.SetWidth(max(1, leftOuter-styles.LogPanel.GetHorizontalFrameSize()))
		m.viewport.SetHeight(logInnerHeight)
		m.packRows = max(1, availHeight-footerHeight-styles.InventoryPanel.GetVerticalFrameSize()-5)
	}

	m.refreshViewportContent()
	m.viewport.GotoBottom()
}

func (m model) View() tea.View {
	if m.quitting {
		return tea.View{}
	}

	if m.width == 0 || m.height == 0 {
		return m.newView("Loading...")
	}
	availWidth, availHeight := renderArea(m.width, m.height)

	checkWidth := max(minContentWidth, availWidth)
	checkLeftOuter, checkCenterOuter, _, checkWide := m.columns(checkWidth)
	checkInputWidth := checkLeftOuter
	if checkWide {
		checkInputWidth = checkCenterOuter
	}
	checkInputLineWidth := max(1, checkInputWidth-styles.InputPanel.GetHorizontalFrameSize())
	m.input.SetWidth(max(1, checkInputLineWidth-2))

	requiredHeight := m.minRenderableHeight(checkWidth)
	requiredTermWidth := m.width
	requiredTermHeight := m.height
	if availWidth < minContentWidth {
		requiredTermWidth = minTerminalWidth
	}
	if availHeight < requiredHeight {
		requiredTermHeight = requiredHeight + outerMarginTop + outerMarginBottom
	}
	if availWidth < minContentWidth || availHeight < requiredHeight {
		warning := resizeMessage(m.width, m.height, requiredTermWidth, requiredTermHeight)
		return m.newView(renderResizeWarning(m.width, warning))
	}

	if m.overlay != overlayNone {
		switch m.overlay {
		case overlaySkillTree:
			return m.newView(m.renderSkillTreeOverlay())
		case overlayPicker:
			return m.newView(m.renderPickerOverlay())
		case overlayMap:
			return m.newView(m.renderMapOverlay())
		default:
			return m.newView(m.renderInventoryOverlay())
		}
	}

	if m.state.Encounter != nil {
		return m.newView(m.renderCombatScreen())
	}

	leftOuter, centerOuter, rightOuter, wide := m.columns(availWidth)
	compact := !wide && availWidth < 80
	footer := renderFooter(availWidth)

	if compact {
		logPanel := styles.LogPanel
		if m.focus == focusLog {
			logPanel = logPanel.BorderForeground(lipgloss.Color(styles.Focus))
		}
		hud := renderHUDPanel(m.state, availWidth)
		logPane := logPanel.Width(availWidth).Render(m.logTitle() + "\n" + m.viewport.View())
		input := renderInputPanel(availWidth, m.input.Value(), m.focus == focusInput)
		column := lipgloss.JoinVertical(lipgloss.Left, hud, logPane, input)
		return m.newView(styles.OuterFrame.Render(lipgloss.JoinVertical(lipgloss.Left, column, footer)))
	}

	if wide {
		hud := renderHUDPanel(m.state, leftOuter)
		footerHeight := lipgloss.Height(footer)
		mapHeight := max(1, availHeight-footerHeight-lipgloss.Height(hud)-styles.InventoryPanel.GetVerticalFrameSize())
		leftColumn := lipgloss.JoinVertical(lipgloss.Left, hud, renderMapPanel(m.state, leftOuter, mapHeight))

		logPanel := styles.LogPanel
		if m.focus == focusLog {
			logPanel = logPanel.BorderForeground(lipgloss.Color(styles.Focus))
		}
		logPane := logPanel.Width(centerOuter).Render(m.logTitle() + "\n" + m.viewport.View())
		input := renderInputPanel(centerOuter, m.input.Value(), m.focus == focusInput)
		centerColumn := lipgloss.JoinVertical(lipgloss.Left, logPane, input)

		rightHeight := max(1, availHeight-footerHeight-styles.InventoryPanel.GetVerticalFrameSize())
		rightColumn := m.renderSidePanel(rightOuter, rightHeight)

		mainRow := lipgloss.JoinHorizontal(
			lipgloss.Top,
			leftColumn, strings.Repeat(" ", wideGapCols),
			centerColumn, strings.Repeat(" ", wideGapCols),
			rightColumn,
		)
		return m.newView(styles.OuterFrame.Render(lipgloss.JoinVertical(lipgloss.Left, mainRow, footer)))
	}

	inputLineWidth := max(1, leftOuter-styles.InputPanel.GetHorizontalFrameSize())
	m.input.SetWidth(max(1, inputLineWidth-2))

	hud := renderHUDPanel(m.state, leftOuter)

	logPanel := styles.LogPanel
	if m.focus == focusLog {
		logPanel = logPanel.BorderForeground(lipgloss.Color(styles.Focus))
	}
	logPane := logPanel.Width(leftOuter).Render(m.logTitle() + "\n" + m.viewport.View())

	input := renderInputPanel(leftOuter, m.input.Value(), m.focus == focusInput)

	leftColumn := lipgloss.JoinVertical(lipgloss.Left, hud, logPane, input)
	rightPanel := m.renderSidePanel(
		rightOuter,
		max(1, lipgloss.Height(leftColumn)-styles.InventoryPanel.GetVerticalFrameSize()),
	)
	mainRow := lipgloss.JoinHorizontal(lipgloss.Top, leftColumn, strings.Repeat(" ", columnGapCols), rightPanel)
	body := lipgloss.JoinVertical(lipgloss.Left, mainRow, footer)
	return m.newView(styles.OuterFrame.Render(body))
}

func (m model) newView(content string) tea.View {
	v := tea.NewView(content)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m model) minRenderableHeight(width int) int {
	leftOuter, centerOuter, _, wide := m.columns(width)
	footerHeight := lipgloss.Height(renderFooter(width))
	minLogOuter := styles.LogPanel.GetVerticalFrameSize() + lipgloss.Height(m.logTitle()) + 1

	if wide {
		inputHeight := lipgloss.Height(renderInputPanel(centerOuter, m.input.Value(), m.focus == focusInput))
		return inputHeight + footerHeight + minLogOuter
	}

	hudHeight := lipgloss.Height(renderHUDPanel(m.state, leftOuter))
	inputHeight := lipgloss.Height(renderInputPanel(leftOuter, m.input.Value(), m.focus == focusInput))
	return hudHeight + inputHeight + footerHeight + minLogOuter
}

// columns chooses between the wide three-column layout and the standard
// two-column layout.
func (m model) columns(totalWidth int) (left, center, right int, wide bool) {
	if totalWidth >= 120 {
		right = min(38, max(30, totalWidth/4))
		left = min(32, max(24, totalWidth/5))
		center = totalWidth - left - right - 2*wideGapCols
		if center >= 40 {
			return left, center, right, true
		}
	}
	l, r := splitColumnOuterWidths(totalWidth)
	return l, 0, r, false
}

func splitColumnOuterWidths(totalWidth int) (int, int) {
	gap := columnGapCols
	right := totalWidth / 3
	minRight := styles.InventoryPanel.GetHorizontalFrameSize() + 18
	minLeft := max(
		styles.SidePanel.GetHorizontalFrameSize()+24,
		max(
			styles.LogPanel.GetHorizontalFrameSize()+24,
			styles.InputPanel.GetHorizontalFrameSize()+24,
		),
	)

	if right < minRight {
		right = minRight
	}
	if right > 36 {
		right = 36
	}
	if right > totalWidth-gap {
		right = max(minRight, totalWidth-gap)
	}

	left := totalWidth - right - gap
	if left < minLeft {
		left = minLeft
		right = max(minRight, totalWidth-left-gap)
	}
	if left+right+gap > totalWidth {
		right = max(minRight, totalWidth-left-gap)
	}
	if right < 1 {
		right = 1
	}
	if left < 1 {
		left = 1
	}

	return left, right
}

func resizeMessage(currentWidth, currentHeight, requiredWidth, requiredHeight int) string {
	return fmt.Sprintf(
		"Terminal too small. Current: %dx%d. Required: at least %dx%d.",
		currentWidth,
		currentHeight,
		requiredWidth,
		requiredHeight,
	)
}

func renderResizeWarning(termWidth int, message string) string {
	availWidth := max(1, termWidth-outerMarginLeft-outerMarginRight)
	wrapped := lipgloss.NewStyle().Width(availWidth).Render(message)
	return styles.OuterFrame.Render(styles.Warn.Render(wrapped))
}

func renderArea(termWidth, termHeight int) (int, int) {
	availWidth := max(1, termWidth-outerMarginLeft-outerMarginRight)
	availHeight := max(1, termHeight-outerMarginTop-outerMarginBottom)
	return availWidth, availHeight
}

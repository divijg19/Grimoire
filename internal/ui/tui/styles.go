package tui

const (
	minTerminalWidth = 60
	minContentWidth  = minTerminalWidth - outerMarginLeft - outerMarginRight
	columnGapCols    = 0

	outerMarginTop    = 0
	outerMarginRight  = 0
	outerMarginBottom = 0
	outerMarginLeft   = 1

	promptPlaceholder   = "Type: help, explore, hunt 2, rest 1, use healing_potion, save"
	welcomeLine         = "Welcome to Grimoire."
	introLine           = "Enter 'help' for commands."
	eventLogTitle       = "Event Log"
	commandsTitle       = "Commands"
	footerHint          = "Enter: run  •  ↑/↓: history  •  Esc: close panel  •  PgUp/PgDn/Home/End | Wheel/Ctrl+J/K: log  •  Ctrl+C: save & quit"
	promptContentHeight = 1
	wheelScrollLines    = 1
)

package ui

import (
	"strings"
	"unicode"
)

// SplitArgs tokenizes a command line, honoring single quotes, double quotes
// and backslash escapes. It keeps empty quoted arguments ("") meaningful.
func SplitArgs(line string) []string {
	var (
		out     []string
		current strings.Builder
		quote   rune
		escaped bool
		inToken bool
	)

	flush := func() {
		if inToken {
			out = append(out, current.String())
			current.Reset()
			inToken = false
		}
	}

	for _, r := range line {
		switch {
		case escaped:
			current.WriteRune(r)
			escaped = false
			inToken = true
		case r == '\\' && quote != '\'':
			escaped = true
			inToken = true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				current.WriteRune(r)
			}
			inToken = true
		case r == '\'' || r == '"':
			quote = r
			inToken = true
		case unicode.IsSpace(r):
			flush()
		default:
			current.WriteRune(r)
			inToken = true
		}
	}
	flush()
	return out
}

// NameArg joins remaining tokens into a single name argument, so
// "Healing Potion", healing_potion and healing-potion all reach the engine.
func NameArg(args []string) string {
	return strings.TrimSpace(strings.Join(args, " "))
}

package cli

import (
	"fmt"
	"io"

	"github.com/divijg19/Grimoire/internal/ui"
)

// PrintHelp prints grouped CLI commands, optionally filtered by topic.
func PrintHelp(w io.Writer, dev bool, topic string) {
	printed := 0
	for _, section := range ui.Sections(dev) {
		if !ui.SectionMatches(section, topic) {
			continue
		}
		printed++
		fmt.Fprintln(w, cs(section.Name, bold, yellow))
		for _, cmd := range section.Commands {
			lines := ui.WrapText(cmd.Help, 48)
			fmt.Fprintf(w, "  %-22s %s\n", cmd.Usage(), c(lines[0], dim))
			for _, extra := range lines[1:] {
				fmt.Fprintf(w, "  %-22s %s\n", "", c(extra, dim))
			}
		}
		fmt.Fprintln(w)
	}
	if printed == 0 {
		fmt.Fprintln(w, c("No help for that topic.", yellow))
	}
}

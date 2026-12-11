// Package cli implements the line-based CLI and REPL.
package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/divijg19/Grimoire/internal/engine"
	"github.com/divijg19/Grimoire/internal/ports"
)

// App is the line-based CLI shell.
type App struct {
	state *engine.State
	store ports.Store
	rng   ports.RNG
	dev   bool

	in  io.Reader
	out io.Writer

	interactive bool
	scanner     *bufio.Scanner
}

// NewApp creates a CLI app bound to stdin/stdout.
func NewApp(state *engine.State, store ports.Store, rng ports.RNG, dev bool) *App {
	return &App{
		state: state,
		store: store,
		rng:   rng,
		dev:   dev,
		in:    os.Stdin,
		out:   os.Stdout,
	}
}

// RunOnce executes a single command without entering the REPL.
func (a *App) RunOnce(args []string) error {
	_, err := a.dispatchArgs(args)
	return err
}

// Run starts the interactive REPL.
func (a *App) Run() {
	a.interactive = true
	a.scanner = bufio.NewScanner(a.in)

	fmt.Fprintln(a.out, cs("Grimoire — interactive mode. Type 'help'.", bold, cyan))
	RenderHUD(a.out, a.state)

	for {
		prompt := "> "
		if a.state.Encounter != nil {
			prompt = "⚔ > "
		}
		fmt.Fprint(a.out, cs(prompt, bold, cyan))
		if !a.scanner.Scan() {
			fmt.Fprintln(a.out, cs("\nExiting and saving...", yellow))
			if err := a.store.Save(a.state); err != nil {
				fmt.Fprintln(a.out, c("Save failed: "+err.Error(), red))
			}
			return
		}

		line := strings.TrimSpace(a.scanner.Text())
		if line == "" {
			continue
		}

		if a.dispatch(line) {
			return
		}
	}
}

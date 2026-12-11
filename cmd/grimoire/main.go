// Command grimoire starts the Grimoire game.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/divijg19/Grimoire/internal/adapters"
	"github.com/divijg19/Grimoire/internal/content"
	"github.com/divijg19/Grimoire/internal/ui"
	"github.com/divijg19/Grimoire/internal/ui/cli"
	"github.com/divijg19/Grimoire/internal/ui/tui"
)

// version is injected at release time with -ldflags "-X main.version=..."
var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "grimoire:", err)
		os.Exit(1)
	}
}

func run() error {
	useCLI := flag.Bool("cli", false, "run the line-based CLI instead of the fullscreen TUI")
	devMode := flag.Bool("dev", false, "start with the Arcane Console unlocked")
	showVersion := flag.Bool("version", false, "print version and exit")

	defaultSave := os.Getenv("GRIMOIRE_SAVE_FILE")
	if defaultSave == "" {
		defaultSave = "grimoire.json"
	}
	savePath := flag.String("save", defaultSave, "save file path")

	defaultTheme := os.Getenv("GRIMOIRE_THEME")
	if defaultTheme == "" {
		defaultTheme = "grimoire"
	}
	themeName := flag.String("theme", defaultTheme, "TUI theme: grimoire, tokyonight, mono, parchment")
	contentPath := flag.String("content", os.Getenv("GRIMOIRE_CONTENT"), "extra Lua content pack")
	defaultGlyphs := os.Getenv("GRIMOIRE_GLYPHS")
	if defaultGlyphs == "" {
		defaultGlyphs = "auto"
	}
	glyphSet := flag.String("glyphs", defaultGlyphs, "glyph set: auto, fancy, mono, ascii")
	flag.Parse()

	if *showVersion {
		fmt.Printf("grimoire %s\n", version)
		return nil
	}

	if err := ui.SetGlyphs(*glyphSet); err != nil {
		return err
	}

	if err := content.LoadDefault(); err != nil {
		return fmt.Errorf("content: %w", err)
	}
	if *contentPath != "" {
		if err := content.LoadFile(*contentPath); err != nil {
			return fmt.Errorf("content %s: %w", *contentPath, err)
		}
	}

	store := adapters.NewJSONStore(*savePath)
	if err := store.Lock(); err != nil {
		return fmt.Errorf("cannot use save file %s: %w", *savePath, err)
	}
	defer func() { _ = store.Unlock() }()

	state, err := store.Load()
	if err != nil {
		if state == nil {
			return err
		}
		fmt.Fprintln(os.Stderr, "warning:", err)
	}

	rng := adapters.NewMathRNG()

	if flag.NArg() > 0 {
		app := cli.NewApp(state, store, rng, *devMode)
		app.RunOnce(flag.Args())
		return nil
	}

	if *useCLI {
		app := cli.NewApp(state, store, rng, *devMode)
		app.Run()
		return nil
	}
	if err := tui.SetTheme(*themeName); err != nil {
		return err
	}
	app := tui.NewApp(state, store, rng, *devMode)
	return app.Run()
}

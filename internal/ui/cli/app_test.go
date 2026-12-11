package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/divijg19/Grimoire/internal/engine"
)

type memStore struct {
	state *engine.State
	saves int
	err   error
}

func (s *memStore) Load() (*engine.State, error) { return s.state, nil }

func (s *memStore) Save(state *engine.State) error {
	s.state = state
	s.saves++
	return s.err
}

type fixedRNG struct{}

func (fixedRNG) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	return 0
}

func (fixedRNG) Float64() float64 { return 0.99 }

func newTestApp(t *testing.T) (*App, *memStore, *bytes.Buffer) {
	t.Helper()
	state := engine.DefaultState()
	store := &memStore{state: &state}
	out := &bytes.Buffer{}
	app := &App{
		state: &state,
		store: store,
		rng:   fixedRNG{},
		in:    strings.NewReader(""),
		out:   out,
	}
	return app, store, out
}

func TestDispatch_HuntRejectsNonInteger(t *testing.T) {
	app, _, out := newTestApp(t)
	sp := app.state.Player.SP

	if quit := app.dispatch("hunt abc"); quit {
		t.Fatalf("hunt should not quit")
	}
	if app.state.Player.SP != sp {
		t.Fatalf("SP changed after an invalid hunt: %d -> %d", sp, app.state.Player.SP)
	}
	if !strings.Contains(out.String(), "hunt expects an integer") {
		t.Fatalf("missing parse error, got: %q", out.String())
	}
}

func TestDispatch_ArcanaGatesDevCommands(t *testing.T) {
	app, store, out := newTestApp(t)

	app.dispatch("set player.hp 10")
	if app.state.Player.HP == 10 {
		t.Fatalf("dev command ran while the console was sealed")
	}
	if !strings.Contains(out.String(), "sealed") {
		t.Fatalf("missing sealed message: %q", out.String())
	}

	app.dispatch("arcana")
	app.dispatch("set player.hp 10")
	if app.state.Player.HP != 10 {
		t.Fatalf("set did not update HP: %d", app.state.Player.HP)
	}
	if store.saves == 0 {
		t.Fatalf("dev set did not save")
	}

	app.dispatch("lock")
	app.dispatch("heal")
	if !strings.Contains(out.String(), "sealed") {
		t.Fatalf("console did not re-lock")
	}
}

func TestDispatch_ExitSignalsQuitAndSaves(t *testing.T) {
	app, store, _ := newTestApp(t)
	if quit := app.dispatch("exit"); !quit {
		t.Fatalf("exit should signal quit")
	}
	if store.saves == 0 {
		t.Fatalf("exit did not save")
	}
}

func TestDispatch_UnknownCommand(t *testing.T) {
	app, _, out := newTestApp(t)
	if quit := app.dispatch("nope"); quit {
		t.Fatalf("unknown command should not quit")
	}
	if !strings.Contains(out.String(), "unknown command") {
		t.Fatalf("missing unknown-command message")
	}
}

func TestRenderHUD_SurvivesExtremeValues(t *testing.T) {
	state := engine.DefaultState()
	state.Player.HP = -5
	state.Player.MaxHP = 0
	state.Player.SP = -3
	state.Player.XP = 999
	state.Player.Gold = -1
	state.Player.Inventory = nil

	var out bytes.Buffer
	RenderHUD(&out, &state)
	RenderHP(&out, &state)
	if out.Len() == 0 {
		t.Fatalf("expected rendered output")
	}
}

func TestBar_ClampsToWidth(t *testing.T) {
	if got := bar(200, 100, 10); strings.Count(got, "█") != 10 {
		t.Fatalf("over-full bar not clamped: %q", got)
	}
	if got := bar(-5, 100, 10); strings.Contains(got, "█") {
		t.Fatalf("negative bar not clamped: %q", got)
	}
	if got := bar(1, 12, 10); !strings.Contains(got, "█") {
		t.Fatalf("single point should show a cell: %q", got)
	}
	if got := bar(5, 0, 4); got != "[    ]" {
		t.Fatalf("zero-max bar = %q", got)
	}
}

func TestPrintHelp_DevSectionOnlyWhenUnlocked(t *testing.T) {
	var locked, unlocked bytes.Buffer
	PrintHelp(&locked, false, "")
	PrintHelp(&unlocked, true, "")

	if strings.Contains(locked.String(), "grant <item>") {
		t.Fatalf("locked help leaked the dev section")
	}
	if !strings.Contains(unlocked.String(), "grant <item>") {
		t.Fatalf("unlocked help is missing the dev section")
	}
}

func TestNewApp_BindsStreams(t *testing.T) {
	state := engine.DefaultState()
	app := NewApp(&state, &memStore{state: &state}, fixedRNG{}, false)
	if app == nil || app.in == nil || app.out == nil {
		t.Fatalf("NewApp did not bind streams")
	}
}

func TestRunOnce_ExecutesSingleCommand(t *testing.T) {
	app, _, out := newTestApp(t)
	if err := app.RunOnce([]string{"quest"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Bounty") {
		t.Fatalf("RunOnce produced no bounty output: %q", out.String())
	}
}

func TestRunOnce_PreservesArguments(t *testing.T) {
	app, _, _ := newTestApp(t)
	app.dev = true
	name := `O'Brien \ the Bold`
	if err := app.RunOnce([]string{"set", "player.name", name}); err != nil {
		t.Fatal(err)
	}
	if app.state.Player.Name != name {
		t.Fatalf("player name = %q, want %q", app.state.Player.Name, name)
	}
}

func TestRunOnce_ReportsErrors(t *testing.T) {
	app, store, _ := newTestApp(t)
	if err := app.RunOnce([]string{"nope"}); err == nil {
		t.Fatal("unknown command succeeded")
	}
	if err := app.RunOnce([]string{"hunt", "abc"}); err == nil {
		t.Fatal("invalid hunt succeeded")
	}
	if err := app.RunOnce([]string{"attack"}); err == nil {
		t.Fatal("attack outside combat succeeded")
	}
	store.err = errors.New("disk unavailable")
	if err := app.RunOnce([]string{"explore"}); !errors.Is(err, store.err) {
		t.Fatalf("explore error = %v, want save failure", err)
	}
}

func TestRun_ProcessesInputAndExits(t *testing.T) {
	app, _, out := newTestApp(t)
	app.in = strings.NewReader("status\narcana\nlock\nexit\n")
	app.Run()
	if !strings.Contains(out.String(), "Grimoire") || !strings.Contains(out.String(), "Goodbye") {
		t.Fatalf("unexpected REPL output: %q", out.String())
	}
}

func TestDispatch_AllCommandFamilies(t *testing.T) {
	app, store, out := newTestApp(t)
	app.state.Player.Gold = 500
	app.state.Player.HP = 10
	app.state.Player.Inventory["healing_potion"] = 1

	run := func(cmd string) {
		t.Helper()
		if quit := app.dispatch(cmd); quit {
			t.Fatalf("%q unexpectedly quit", cmd)
		}
	}

	for _, cmd := range []string{"travel", "travel whispering_woods", "hunt 1"} {
		run(cmd)
	}
	for app.state.Encounter != nil {
		run("attack")
	}

	for _, cmd := range []string{
		"rest 1",
		"use healing_potion",
		"travel starting_village",
		"shop",
		"buy bread",
		"sell bread",
		"inn",
		"equip rusty_dagger",
		"unequip weapon",
		"quest",
		"pack",
		"explore",
		"arcana",
		"grant elixir 2",
		"heal",
		"xp 50",
		"gold 10",
		"spawn goblin",
		"save",
		"lock",
	} {
		run(cmd)
	}

	rendered := out.String()
	for _, want := range []string{"Travel to which location?", "Shop", "Bounty", "Arcane Console"} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("missing %q in output: %q", want, rendered)
		}
	}
	if store.saves == 0 {
		t.Fatalf("no command auto-saved")
	}
}

func TestItemName_AndPrettyID(t *testing.T) {
	if got := itemName("healing_potion"); got != "Healing Potion" {
		t.Fatalf("itemName = %q", got)
	}
	if got := itemName("mystery-item"); got != "Mystery Item" {
		t.Fatalf("fallback itemName = %q", got)
	}
	if got := prettyID("stone_troll"); got != "Stone Troll" {
		t.Fatalf("prettyID = %q", got)
	}
}

func TestPrintHelp_TopicFilters(t *testing.T) {
	var out bytes.Buffer
	PrintHelp(&out, false, "combat")
	text := out.String()
	if !strings.Contains(text, "attack") {
		t.Fatalf("combat help missing attack: %q", text)
	}
	if strings.Contains(text, "travel") {
		t.Fatalf("combat help leaked travel: %q", text)
	}
}

func TestDispatch_ExpeditionTravelMenu(t *testing.T) {
	app, _, out := newTestApp(t)

	app.dispatch("explore")
	if app.state.Expedition == nil {
		t.Fatalf("explore did not start an expedition")
	}
	for app.state.Encounter != nil {
		app.dispatch("attack")
	}

	app.dispatch("travel")
	if !strings.Contains(out.String(), "Travel to which room?") {
		t.Fatalf("travel did not list rooms: %q", out.String())
	}

	target := engine.AdjacentNodes(app.state)[0]
	app.dispatch("travel " + target.Name)
	if app.state.Expedition.Current != target.ID {
		t.Fatalf("current = %q, want %q", app.state.Expedition.Current, target.ID)
	}
}

func TestDispatch_MapCommand(t *testing.T) {
	app, _, out := newTestApp(t)
	app.dispatch("explore")
	for app.state.Encounter != nil {
		app.dispatch("attack")
	}

	app.dispatch("map")
	text := out.String()
	if !strings.Contains(text, "Expedition") || !strings.Contains(text, "Exits:") {
		t.Fatalf("map output missing sections: %q", text)
	}
}

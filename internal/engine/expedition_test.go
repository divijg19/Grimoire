package engine

import (
	"strings"
	"testing"
)

func TestNormalizeExpedition_DropsOversizedSave(t *testing.T) {
	state := DefaultState()
	state.Expedition = GenerateExpedition(&lcg{s: 1}, 10)
	if rows := ExpeditionMap(state.Expedition); len(rows) != state.Expedition.Height {
		t.Fatal("largest generated map could not be rendered")
	}
	state.Expedition.Width++
	if rows := ExpeditionMap(state.Expedition); rows != nil {
		t.Fatal("oversized map was rendered")
	}
	state.NormalizeExpedition()
	if state.Expedition != nil {
		t.Fatal("oversized map survived save normalization")
	}
}

func TestGenerateExpedition_DeterministicAndConnected(t *testing.T) {
	a := GenerateExpedition(&lcg{s: 42}, 3)
	b := GenerateExpedition(&lcg{s: 42}, 3)

	if a.Width != b.Width || a.Height != b.Height || len(a.Nodes) != len(b.Nodes) {
		t.Fatalf("generation is not deterministic")
	}
	for id, node := range a.Nodes {
		other := b.Nodes[id]
		if other == nil || node.Kind != other.Kind || node.Name != other.Name || len(node.Links) != len(other.Links) {
			t.Fatalf("node %s diverged", id)
		}
	}

	dist := nodeDistances(a)
	if len(dist) != len(a.Nodes) {
		t.Fatalf("map is not connected: %d/%d reachable", len(dist), len(a.Nodes))
	}
	for id, node := range a.Nodes {
		if node.X < 0 || node.X >= a.Width || node.Y < 0 || node.Y >= a.Height {
			t.Fatalf("node %s is out of bounds: %d,%d", id, node.X, node.Y)
		}
		for _, link := range node.Links {
			if !linked(a.Nodes[link], id) {
				t.Fatalf("link %s -> %s is not reciprocal", id, link)
			}
		}
	}
	if a.Nodes[a.Start].Kind != NodeVillage {
		t.Fatalf("start is not a village")
	}
	if a.Nodes[a.Boss].Kind != NodeBoss {
		t.Fatalf("boss node is not a boss")
	}
}

func TestGenerateExpedition_HasSpecialNodes(t *testing.T) {
	exp := GenerateExpedition(&lcg{s: 7}, 2)
	kinds := map[string]int{}
	for _, node := range exp.Nodes {
		kinds[node.Kind]++
	}
	for _, kind := range []string{NodeChest, NodeQuest, NodeShrine, NodeWild, NodeBare} {
		if kinds[kind] == 0 {
			t.Fatalf("missing %s node: %+v", kind, kinds)
		}
	}
}

func TestEmbarkAndExplore(t *testing.T) {
	state := DefaultState()
	rng := &lcg{s: 3}

	events, err := Embark(&state, rng)
	if err != nil {
		t.Fatalf("embark: %v", err)
	}
	if state.Expedition == nil || state.Expedition.Current != state.Expedition.Start {
		t.Fatalf("expedition not initialized")
	}
	if state.Meta.Location != DefaultLocation {
		t.Fatalf("location = %q", state.Meta.Location)
	}
	if len(events) == 0 {
		t.Fatalf("embark produced no events")
	}

	if _, err := Embark(&state, rng); err == nil {
		t.Fatalf("second embark should fail")
	}

	before := state.Expedition.Current
	if _, err := Explore(&state, rng); err != nil {
		t.Fatalf("explore: %v", err)
	}
	if state.Expedition.Current == before {
		t.Fatalf("explore did not move")
	}
	if !state.Expedition.Nodes[state.Expedition.Current].Visited {
		t.Fatalf("entered node is not visited")
	}
}

func TestTravelNode_RequiresAdjacency(t *testing.T) {
	state := DefaultState()
	if _, err := Embark(&state, &lcg{s: 4}); err != nil {
		t.Fatalf("embark: %v", err)
	}

	adjacent := AdjacentNodes(&state)
	if len(adjacent) == 0 {
		t.Fatalf("no adjacent nodes")
	}
	if _, err := TravelNode(&state, adjacent[0].ID, &lcg{s: 5}); err != nil {
		t.Fatalf("adjacent travel: %v", err)
	}

	nonAdjacent := ""
	for id := range state.Expedition.Nodes {
		if id != state.Expedition.Current && !linked(state.Expedition.Nodes[state.Expedition.Current], id) {
			nonAdjacent = id
			break
		}
	}
	if nonAdjacent != "" {
		if _, err := TravelNode(&state, nonAdjacent, &lcg{s: 6}); err == nil {
			t.Fatalf("non-adjacent travel should fail")
		}
	}
}

func TestResolveNode_ChestAndBare(t *testing.T) {
	state := DefaultState()
	state.Expedition = GenerateExpedition(&lcg{s: 8}, 1)

	node := state.Expedition.Nodes[state.Expedition.Start]
	node.Kind = NodeChest
	node.Loot = []string{"healing_potion"}
	node.Gold = 25
	node.Cleared = false
	gold := state.Player.Gold

	events := resolveNode(&state, node, &lcg{s: 9})
	if !node.Cleared {
		t.Fatalf("chest was not cleared")
	}
	if state.Player.Gold != gold+25 {
		t.Fatalf("chest gold = %d, want %d", state.Player.Gold, gold+25)
	}
	if !HasItem(&state.Player, "healing_potion", 1) {
		t.Fatalf("chest loot missing")
	}
	if len(events) == 0 {
		t.Fatalf("chest produced no events")
	}

	bare := state.Expedition.Nodes[state.Expedition.Current]
	bare.Kind = NodeBare
	bare.Cleared = false
	events = resolveNode(&state, bare, &lcg{s: 10})
	if !bare.Cleared || len(events) == 0 {
		t.Fatalf("bare node did not resolve with the wilderness roll")
	}
}

func TestBossVictoryCompletesExpedition(t *testing.T) {
	state := DefaultState()
	state.Expedition = GenerateExpedition(&lcg{s: 11}, 1)
	state.Expedition.Current = state.Expedition.Boss
	node := state.Expedition.Nodes[state.Expedition.Boss]
	node.Kind = NodeBoss
	node.Pending = true

	if _, err := BeginEncounter(&state, Enemies[node.Enemy], &lcg{s: 12}, 1); err != nil {
		t.Fatalf("begin: %v", err)
	}
	state.Encounter.EnemyHP = 1
	events := CombatAttack(&state, &lcg{s: 13})

	if !state.Expedition.Complete {
		t.Fatalf("boss victory did not complete the expedition")
	}
	if state.Meta.Expeditions != 1 {
		t.Fatalf("expeditions = %d, want 1", state.Meta.Expeditions)
	}
	found := false
	for _, e := range events {
		if _, ok := e.(ExpeditionCompleted); ok {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing ExpeditionCompleted event")
	}
}

func TestDefeatReturnsToExpeditionStart(t *testing.T) {
	state := DefaultState()
	state.Expedition = GenerateExpedition(&lcg{s: 14}, 1)
	for id := range state.Expedition.Nodes {
		if id != state.Expedition.Start {
			state.Expedition.Current = id
			break
		}
	}
	node := state.Expedition.Nodes[state.Expedition.Current]
	node.Pending = true
	state.Player.HP = 0

	HandleDefeat(&state)
	if state.Expedition.Current != state.Expedition.Start {
		t.Fatalf("defeat did not return to the expedition start")
	}
	if state.Expedition.Nodes[state.Expedition.Start] == nil {
		t.Fatalf("start node missing")
	}
}

func TestNormalizeExpedition_DropsInvalidMap(t *testing.T) {
	state := DefaultState()
	state.Expedition = &Expedition{
		Width: 1, Height: 1, Danger: 1,
		Nodes:   map[string]*MapNode{"n_0_0": {ID: "n_0_0", Links: []string{"missing"}}},
		Current: "n_0_0", Start: "n_0_0", Boss: "n_0_0",
	}
	state.Normalize()
	if state.Expedition != nil {
		t.Fatalf("invalid expedition survived normalization")
	}
}

func TestExpeditionPlaythrough_Invariants(t *testing.T) {
	state := DefaultState()
	rng := &lcg{s: 99}

	for i := 0; i < 400; i++ {
		if state.Encounter != nil {
			ResolveEncounter(&state, rng)
		}
		if _, err := Explore(&state, rng); err != nil {
			// Dead ends and level gates are acceptable; the map must stay valid.
			if !strings.Contains(err.Error(), "no paths") {
				t.Fatalf("step %d: %v", i, err)
			}
		}
		if state.Expedition == nil {
			t.Fatalf("step %d: expedition disappeared", i)
		}
		if state.Expedition.Nodes[state.Expedition.Current] == nil {
			t.Fatalf("step %d: current node missing", i)
		}
		if state.Player.HP < 0 || state.Player.HP > state.Player.MaxHP {
			t.Fatalf("step %d: HP out of bounds", i)
		}
		if state.Player.SP < 0 || state.Player.SP > state.Player.MaxSP {
			t.Fatalf("step %d: SP out of bounds: %d/%d", i, state.Player.SP, state.Player.MaxSP)
		}
	}
}

func TestExpeditionHelpers_VisibilitySummaryAndDanger(t *testing.T) {
	exp := GenerateExpedition(&lcg{s: 21}, 2)
	exp.Nodes[exp.Start].Visited = true

	visible := VisibleNodes(exp)
	if !visible[exp.Start] {
		t.Fatalf("start node is not visible")
	}
	for _, link := range exp.Nodes[exp.Start].Links {
		if !visible[link] {
			t.Fatalf("neighbour %q is not visible", link)
		}
	}

	summary := ExpeditionSummaryOf(exp)
	if summary.Total != len(exp.Nodes) {
		t.Fatalf("summary total = %d, want %d", summary.Total, len(exp.Nodes))
	}
	if summary.Chests == 0 || summary.Shrines == 0 || summary.Quests == 0 {
		t.Fatalf("summary missed special nodes: %+v", summary)
	}

	state := DefaultState()
	for _, node := range exp.Nodes {
		danger := NodeDanger(&state, node)
		if danger < 0 || danger > 5 {
			t.Fatalf("danger out of range for %s: %d", node.ID, danger)
		}
	}
}

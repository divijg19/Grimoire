package engine

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Map node kinds.
const (
	NodeVillage = "village"
	NodeWild    = "wild"
	NodeBare    = "bare"
	NodeChest   = "chest"
	NodeQuest   = "quest"
	NodeShrine  = "shrine"
	NodeBoss    = "boss"
)

// MapNode is one room on an expedition map.
type MapNode struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	X        int      `json:"x"`
	Y        int      `json:"y"`
	Kind     string   `json:"kind"`
	Location string   `json:"location,omitempty"`
	Links    []string `json:"links,omitempty"`

	Visited bool `json:"visited,omitempty"`
	Cleared bool `json:"cleared,omitempty"`
	Pending bool `json:"pending,omitempty"`

	Enemy string   `json:"enemy,omitempty"`
	Loot  []string `json:"loot,omitempty"`
	Gold  int      `json:"gold,omitempty"`
}

// Expedition is a generated run map, persisted with the save.
type Expedition struct {
	Seed     int64               `json:"seed"`
	Width    int                 `json:"width"`
	Height   int                 `json:"height"`
	Nodes    map[string]*MapNode `json:"nodes"`
	Current  string              `json:"current"`
	Start    string              `json:"start"`
	Boss     string              `json:"boss"`
	Danger   int                 `json:"danger"`
	Complete bool                `json:"complete,omitempty"`
}

type cell struct{ x, y int }

func nodeID(c cell) string { return fmt.Sprintf("n_%d_%d", c.x, c.y) }

var mapAdjectives = []string{
	"Whispering", "Ashen", "Moonlit", "Sunken", "Broken", "Ember", "Frost", "Hollow",
	"Gilded", "Mossy", "Silent", "Crimson", "Pale", "Iron", "Wandering", "Forgotten",
}
var mapNouns = []string{
	"Hollow", "Ridge", "Crossing", "Grove", "Ruins", "Cavern", "Shrine", "Path",
	"Clearing", "Bastion", "Marsh", "Spire", "Gate", "Glade", "Cairn", "Reach",
}

func uniqueNodeName(rng RNG, used map[string]bool) string {
	for attempt := 0; attempt < 200; attempt++ {
		name := mapAdjectives[rng.Intn(len(mapAdjectives))] + " " + mapNouns[rng.Intn(len(mapNouns))]
		if !used[NormalizeID(name)] {
			used[NormalizeID(name)] = true
			return name
		}
	}
	for i := 2; ; i++ {
		name := fmt.Sprintf("Unnamed Reach %d", i)
		if !used[NormalizeID(name)] {
			used[NormalizeID(name)] = true
			return name
		}
	}
}

const (
	baseExpeditionWidth  = 5
	baseExpeditionHeight = 4
	maxExpeditionGrowth  = 3
)

func (exp *Expedition) hasValidSize() bool {
	return exp.Width > 0 && exp.Width <= baseExpeditionWidth+maxExpeditionGrowth &&
		exp.Height > 0 && exp.Height <= baseExpeditionHeight+maxExpeditionGrowth
}

// GenerateExpedition builds a connected grid map scaled by danger.
func GenerateExpedition(rng RNG, danger int) *Expedition {
	if danger < 1 {
		danger = 1
	}
	w := baseExpeditionWidth + min(maxExpeditionGrowth, danger/2)
	h := baseExpeditionHeight + min(maxExpeditionGrowth, danger/2)

	start := cell{rng.Intn(w), 0}
	bossCell := cell{rng.Intn(w), h - 1}

	cells := map[cell]bool{}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			cells[cell{x, y}] = true
		}
	}
	for _, c := range sortedCells(cells) {
		if c == start || c == bossCell {
			continue
		}
		if rng.Intn(100) < 22 {
			delete(cells, c)
		}
	}
	carvePath(cells, start, bossCell)
	component := gridComponent(cells, start)
	for c := range cells {
		if !component[c] {
			delete(cells, c)
		}
	}

	exp := &Expedition{
		Seed:   int64(rng.Intn(1 << 30)),
		Width:  w,
		Height: h,
		Nodes:  map[string]*MapNode{},
		Danger: danger,
	}
	usedNames := map[string]bool{}
	for _, c := range sortedCells(cells) {
		exp.Nodes[nodeID(c)] = &MapNode{
			ID: nodeID(c), Name: uniqueNodeName(rng, usedNames), X: c.x, Y: c.y,
		}
	}
	exp.Start = nodeID(start)

	// Randomized spanning tree over the grid, then extra loops.
	visited := map[cell]bool{start: true}
	stack := []cell{start}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		next, ok := randomUnvisitedNeighbor(cells, visited, cur, rng)
		if !ok {
			stack = stack[:len(stack)-1]
			continue
		}
		linkNodes(exp.Nodes[nodeID(cur)], exp.Nodes[nodeID(next)])
		visited[next] = true
		stack = append(stack, next)
	}
	for _, c := range sortedCells(cells) {
		for _, d := range []cell{{1, 0}, {0, 1}} {
			n := cell{c.x + d.x, c.y + d.y}
			if cells[n] && !linked(exp.Nodes[nodeID(c)], nodeID(n)) && rng.Intn(100) < 30 {
				linkNodes(exp.Nodes[nodeID(c)], exp.Nodes[nodeID(n)])
			}
		}
	}

	dist := nodeDistances(exp)
	farthest := exp.Start
	for id, d := range dist {
		if d > dist[farthest] || (d == dist[farthest] && id < farthest) {
			farthest = id
		}
	}
	exp.Boss = farthest

	maxDist := max(1, dist[exp.Boss])
	for _, id := range sortedNodeIDs(exp) {
		node := exp.Nodes[id]
		switch id {
		case exp.Start:
			node.Kind = NodeVillage
			node.Location = DefaultLocation
			node.Cleared = true
			continue
		case exp.Boss:
			node.Kind = NodeBoss
			node.Location = "ashen_peaks"
			node.Enemy = bossEnemy(danger)
			continue
		}

		ratio := float64(dist[id]) / float64(maxDist)
		node.Kind = rollNodeKind(rng, ratio)
		node.Location = locationForDepth(ratio)
		if node.Kind == NodeWild {
			node.Enemy = randomEnemyAt(node.Location, rng)
		}
		if node.Kind == NodeChest {
			node.Loot, node.Gold = rollChestLoot(rng, ratio, danger)
		}
	}

	ensureNodeKind(exp, rng, NodeChest)
	ensureNodeKind(exp, rng, NodeQuest)
	ensureNodeKind(exp, rng, NodeShrine)

	exp.Current = exp.Start
	return exp
}

func sortedCells(cells map[cell]bool) []cell {
	out := make([]cell, 0, len(cells))
	for c := range cells {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].y != out[j].y {
			return out[i].y < out[j].y
		}
		return out[i].x < out[j].x
	})
	return out
}

func sortedNodeIDs(exp *Expedition) []string {
	ids := make([]string, 0, len(exp.Nodes))
	for id := range exp.Nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func carvePath(cells map[cell]bool, from, to cell) {
	x, y := from.x, from.y
	cells[cell{x, y}] = true
	for y != to.y {
		if to.y > y {
			y++
		} else {
			y--
		}
		cells[cell{x, y}] = true
	}
	for x != to.x {
		if to.x > x {
			x++
		} else {
			x--
		}
		cells[cell{x, y}] = true
	}
}

func gridComponent(cells map[cell]bool, start cell) map[cell]bool {
	seen := map[cell]bool{}
	if !cells[start] {
		return seen
	}
	queue := []cell{start}
	seen[start] = true
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, d := range []cell{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := cell{c.x + d.x, c.y + d.y}
			if cells[n] && !seen[n] {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	return seen
}

func randomUnvisitedNeighbor(cells, visited map[cell]bool, c cell, rng RNG) (cell, bool) {
	options := []cell{}
	for _, d := range []cell{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		n := cell{c.x + d.x, c.y + d.y}
		if cells[n] && !visited[n] {
			options = append(options, n)
		}
	}
	if len(options) == 0 {
		return cell{}, false
	}
	return options[rng.Intn(len(options))], true
}

func linkNodes(a, b *MapNode) {
	if a == nil || b == nil || linked(a, b.ID) {
		return
	}
	a.Links = append(a.Links, b.ID)
	b.Links = append(b.Links, a.ID)
}

func linked(a *MapNode, id string) bool {
	if a == nil {
		return false
	}
	for _, l := range a.Links {
		if l == id {
			return true
		}
	}
	return false
}

func nodeDistances(exp *Expedition) map[string]int {
	dist := map[string]int{exp.Start: 0}
	queue := []string{exp.Start}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		node := exp.Nodes[id]
		if node == nil {
			continue
		}
		for _, next := range node.Links {
			if _, ok := dist[next]; ok {
				continue
			}
			dist[next] = dist[id] + 1
			queue = append(queue, next)
		}
	}
	return dist
}

func rollNodeKind(rng RNG, ratio float64) string {
	weights := []struct {
		kind string
		w    int
	}{
		{NodeBare, 40},
		{NodeWild, 25 + int(20*ratio)},
		{NodeChest, 8},
		{NodeQuest, 8},
		{NodeShrine, 6},
		{NodeVillage, 2},
	}
	total := 0
	for _, w := range weights {
		total += w.w
	}
	roll := rng.Intn(total)
	cum := 0
	for _, w := range weights {
		cum += w.w
		if roll < cum {
			return w.kind
		}
	}
	return NodeBare
}

func locationForDepth(ratio float64) string {
	switch {
	case ratio < 0.25:
		return "whispering_woods"
	case ratio < 0.5:
		return "ruined_keep"
	case ratio < 0.75:
		return "ember_caverns"
	default:
		return "ashen_peaks"
	}
}

func randomEnemyAt(locationID string, rng RNG) string {
	loc := GetLocation(locationID)
	if len(loc.Enemies) == 0 {
		return "goblin"
	}
	return loc.Enemies[rng.Intn(len(loc.Enemies))]
}

func bossEnemy(danger int) string {
	switch {
	case danger <= 2:
		return "orc"
	case danger <= 4:
		return "stone_troll"
	default:
		return "dragon_whelp"
	}
}

func rollChestLoot(rng RNG, ratio float64, danger int) ([]string, int) {
	shallow := []string{"bread", "healing_potion", "torch", "rusty_dagger"}
	mid := []string{"elixir", "bone_shield", "iron_sword", "greater_healing_potion"}
	deep := []string{"leather_armor", "troll_hide", "orcish_blade", "essence_shard", "tome_of_insight"}

	pool := shallow
	switch {
	case ratio >= 0.7:
		pool = deep
	case ratio >= 0.4:
		pool = mid
	}

	count := 2 + rng.Intn(2)
	loot := make([]string, 0, count)
	for i := 0; i < count; i++ {
		loot = append(loot, pool[rng.Intn(len(pool))])
	}
	gold := 20 + danger*10 + rng.Intn(40)
	return loot, gold
}

func ensureNodeKind(exp *Expedition, rng RNG, kind string) {
	for _, n := range exp.Nodes {
		if n.Kind == kind {
			return
		}
	}
	candidates := make([]*MapNode, 0)
	for id, n := range exp.Nodes {
		if id == exp.Start || id == exp.Boss {
			continue
		}
		if n.Kind == NodeBare || n.Kind == NodeWild {
			candidates = append(candidates, n)
		}
	}
	if len(candidates) == 0 {
		return
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].ID < candidates[j].ID })
	node := candidates[rng.Intn(len(candidates))]
	node.Kind = kind
	if kind == NodeChest {
		node.Loot, node.Gold = rollChestLoot(rng, 0.5, exp.Danger)
	}
}

// ================================
// Movement and resolution
// ================================

// FindNode resolves a node by ID or display name.
func FindNode(exp *Expedition, raw string) *MapNode {
	if exp == nil {
		return nil
	}
	raw = strings.TrimSpace(raw)
	if node, ok := exp.Nodes[raw]; ok {
		return node
	}
	want := NormalizeID(raw)
	for _, node := range exp.Nodes {
		if NormalizeID(node.Name) == want {
			return node
		}
	}
	return nil
}

// AdjacentNodes returns linked nodes sorted by name.
func AdjacentNodes(state *State) []*MapNode {
	if state.Expedition == nil {
		return nil
	}
	cur := state.Expedition.Nodes[state.Expedition.Current]
	if cur == nil {
		return nil
	}
	out := make([]*MapNode, 0, len(cur.Links))
	for _, id := range cur.Links {
		if node := state.Expedition.Nodes[id]; node != nil {
			out = append(out, node)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Embark generates and enters a new expedition.
func Embark(state *State, rng RNG) (Events, error) {
	if state.Expedition != nil && !state.Expedition.Complete {
		return nil, errors.New("an expedition is already active")
	}
	danger := 1 + state.Player.Level/5 + state.Meta.Expeditions
	exp := GenerateExpedition(rng, danger)
	state.Expedition = exp
	exp.Nodes[exp.Start].Visited = true
	state.Meta.CommandCount++
	state.Meta.Location = exp.Nodes[exp.Start].Location

	return Events{ExpeditionStarted{Seed: exp.Seed, Nodes: len(exp.Nodes), Danger: danger}}, nil
}

// Explore takes a step on the expedition map, generating one on first use.
// Bare nodes keep the original randomized wilderness roll.
func Explore(state *State, rng RNG) (Events, error) {
	if !state.Player.IsAlive() {
		return nil, errors.New("player is down (HP 0)")
	}
	if state.Encounter != nil {
		return nil, errors.New("finish the current encounter first")
	}

	events := Events{}
	if state.Expedition == nil || state.Expedition.Complete {
		embarkEvents, err := Embark(state, rng)
		if err != nil {
			return nil, err
		}
		events = append(events, embarkEvents...)
		if state.Expedition == nil {
			return events, nil
		}
	}

	options := AdjacentNodes(state)
	if len(options) == 0 {
		return events, errors.New("no paths remain from here")
	}
	// Prefer unvisited rooms so exploration keeps revealing the map.
	unvisited := make([]*MapNode, 0, len(options))
	for _, node := range options {
		if !node.Visited {
			unvisited = append(unvisited, node)
		}
	}
	pool := options
	if len(unvisited) > 0 {
		pool = unvisited
	}
	target := pool[rng.Intn(len(pool))]

	moveEvents, err := TravelNode(state, target.ID, rng)
	events = append(events, moveEvents...)
	return events, err
}

// TravelNode enters an adjacent room and resolves it.
func TravelNode(state *State, raw string, rng RNG) (Events, error) {
	exp := state.Expedition
	if exp == nil {
		return nil, errors.New("no expedition is active")
	}
	node := FindNode(exp, raw)
	if node == nil {
		return nil, fmt.Errorf("unknown place %q", raw)
	}
	if node.ID == exp.Current {
		return Events{Traveled{LocationID: node.Location, Name: node.Name}}, nil
	}
	cur := exp.Nodes[exp.Current]
	if cur == nil || !linked(cur, node.ID) {
		return nil, fmt.Errorf("%s is not adjacent", node.Name)
	}

	exp.Current = node.ID
	node.Visited = true
	state.Meta.CommandCount++
	if node.Location != "" {
		state.Meta.Location = node.Location
	}
	events := make(Events, 0, 4)
	events = append(events, Traveled{LocationID: node.Location, Name: node.Name})
	events = append(events, resolveNode(state, node, rng)...)
	return events, nil
}

func resolveNode(state *State, node *MapNode, rng RNG) Events {
	if node == nil || node.Cleared || node.Pending {
		return nil
	}

	switch node.Kind {
	case NodeVillage:
		node.Cleared = true
		return nil

	case NodeBare:
		events, _ := ExploreWilderness(state, rng)
		if state.Encounter != nil {
			node.Pending = true
			return events
		}
		node.Cleared = true
		return append(events, NodeCleared{NodeID: node.ID, Name: node.Name, Kind: node.Kind})

	case NodeWild, NodeBoss:
		enemy, ok := Enemies[node.Enemy]
		if !ok {
			enemy = Enemies[randomEnemyAt(node.Location, rng)]
		}
		events, err := BeginEncounter(state, enemy, rng, 1)
		if err == nil {
			node.Pending = true
		}
		return events

	case NodeChest:
		events := Events{}
		if node.Gold > 0 {
			events = append(events, GainGold(state, node.Gold)...)
		}
		for _, id := range node.Loot {
			events = append(events, GainItem(state, id, 1)...)
		}
		node.Cleared = true
		return append(events, NodeCleared{NodeID: node.ID, Name: node.Name, Kind: node.Kind})

	case NodeQuest:
		quest, _, target := ActiveQuest(state)
		events := AdvanceQuest(state, quest.Kind, target)
		events = append(events, GainGold(state, 10+5*state.Player.Level)...)
		node.Cleared = true
		return append(events, NodeCleared{NodeID: node.ID, Name: node.Name, Kind: node.Kind})

	case NodeShrine:
		events := Events{}
		if rng.Intn(2) == 0 {
			before := state.Player.HP
			state.Player.HP = state.Player.MaxHP
			if healed := state.Player.HP - before; healed > 0 {
				events = append(events, HPRestored{Amount: healed})
			}
		} else {
			state.Player.SkillPoints++
			events = append(events, SkillPointGained{Amount: 1})
		}
		node.Cleared = true
		return append(events, NodeCleared{NodeID: node.ID, Name: node.Name, Kind: node.Kind})
	}
	return nil
}

// NormalizeExpedition drops or repairs a persisted map.
func (s *State) NormalizeExpedition() {
	exp := s.Expedition
	if exp == nil {
		return
	}
	if !exp.hasValidSize() || exp.Danger < 1 ||
		exp.Nodes[exp.Current] == nil || exp.Nodes[exp.Start] == nil || exp.Nodes[exp.Boss] == nil {
		s.Expedition = nil
		return
	}
	for id, node := range exp.Nodes {
		if node == nil || NormalizeID(id) != id {
			delete(exp.Nodes, id)
			continue
		}
		node.Links = dedupeStrings(node.Links)
		for _, link := range node.Links {
			if exp.Nodes[link] == nil {
				s.Expedition = nil
				return
			}
		}
		if node.Location != "" {
			if _, ok := Locations[node.Location]; !ok {
				node.Location = DefaultLocation
			}
		}
	}
	if node := exp.Nodes[exp.Current]; node != nil && node.Location != "" {
		s.Meta.Location = node.Location
	}
	if s.Encounter == nil {
		for _, node := range exp.Nodes {
			node.Pending = false
		}
	}
}

// ExpeditionMap returns nodes in row-major order for rendering.
func ExpeditionMap(exp *Expedition) [][]*MapNode {
	if exp == nil || !exp.hasValidSize() {
		return nil
	}
	rows := make([][]*MapNode, exp.Height)
	for y := 0; y < exp.Height; y++ {
		rows[y] = make([]*MapNode, exp.Width)
		for x := 0; x < exp.Width; x++ {
			rows[y][x] = exp.Nodes[nodeID(cell{x, y})]
		}
	}
	return rows
}

// ExpeditionSummary aggregates map progress for the UI.
type ExpeditionSummary struct {
	Total, Visited, Cleared int
	Chests, ChestsCleared   int
	Shrines, ShrinesCleared int
	Quests, QuestsCleared   int
	BossCleared             bool
	Danger                  int
}

// ExpeditionSummaryOf counts map progress.
func ExpeditionSummaryOf(exp *Expedition) ExpeditionSummary {
	summary := ExpeditionSummary{}
	if exp == nil {
		return summary
	}
	summary.Danger = exp.Danger
	for _, node := range exp.Nodes {
		summary.Total++
		if node.Visited {
			summary.Visited++
		}
		if node.Cleared {
			summary.Cleared++
		}
		switch node.Kind {
		case NodeChest:
			summary.Chests++
			if node.Cleared {
				summary.ChestsCleared++
			}
		case NodeShrine:
			summary.Shrines++
			if node.Cleared {
				summary.ShrinesCleared++
			}
		case NodeQuest:
			summary.Quests++
			if node.Cleared {
				summary.QuestsCleared++
			}
		case NodeBoss:
			if node.Cleared {
				summary.BossCleared = true
			}
		}
	}
	return summary
}

// VisibleNodes returns visited rooms and their immediate neighbours.
func VisibleNodes(exp *Expedition) map[string]bool {
	out := map[string]bool{}
	if exp == nil {
		return out
	}
	for id, node := range exp.Nodes {
		if !node.Visited {
			continue
		}
		out[id] = true
		for _, link := range node.Links {
			out[link] = true
		}
	}
	return out
}

// NodeDanger estimates a room's threat from its enemy and the player's level.
func NodeDanger(state *State, node *MapNode) int {
	if node == nil {
		return 0
	}
	switch node.Kind {
	case NodeVillage:
		return 0
	case NodeBoss:
		return 5
	case NodeChest, NodeShrine, NodeQuest:
		return 1
	}

	enemy, ok := Enemies[node.Enemy]
	if !ok {
		return 1
	}
	power := enemy.HP/4 + enemy.AttackMax + enemy.XP/5
	playerPower := 4 + state.Player.Level*3
	return min(5, max(1, 2+(power-playerPower)/3))
}

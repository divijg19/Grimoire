package cli

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/divijg19/Grimoire/internal/engine"
	"github.com/divijg19/Grimoire/internal/ui"
)

// dispatch runs one command. It returns true when the shell should exit.
func (a *App) dispatch(line string) bool {
	quit, err := a.dispatchArgs(ui.SplitArgs(line))
	if err != nil {
		fmt.Fprintln(a.out, c(err.Error(), red))
	}
	return quit
}

func (a *App) dispatchArgs(parts []string) (bool, error) {
	if len(parts) == 0 {
		return false, nil
	}
	cmd := parts[0]
	args := parts[1:]

	if a.state.Encounter != nil && !combatAllowed(cmd) {
		return false, errors.New("finish the encounter first: attack, defend, flee, use <item>, status")
	}
	if a.state.Encounter == nil {
		switch cmd {
		case "attack", "a", "defend", "d", "flee", "f":
			return false, errors.New("no active encounter")
		}
	}

	var (
		events engine.Events
		err    error
	)

	switch cmd {

	case "help", "?":
		PrintHelp(a.out, a.dev, ui.NameArg(args))
		return false, nil

	case "status":
		if a.state.Encounter != nil {
			a.showCombatStatus()
		} else {
			RenderHUD(a.out, a.state)
		}
		return false, nil

	case "attack", "a":
		events = engine.CombatAttack(a.state, a.rng)

	case "defend", "d":
		events = engine.CombatDefend(a.state, a.rng)

	case "flee", "f":
		events = engine.CombatFlee(a.state, a.rng)

	case "explore":
		events, err = engine.Explore(a.state, a.rng)

	case "hunt":
		extra, parseErr := intArg(args, 0, "hunt expects an integer extra_sp")
		if parseErr != nil {
			return false, parseErr
		}
		events, err = engine.Hunt(a.state, extra, a.rng)

	case "rest":
		sp, parseErr := intArg(args, 1, "rest expects an integer sp amount")
		if parseErr != nil {
			return false, parseErr
		}
		events, err = engine.Rest(a.state, sp)

	case "use":
		itemID := ui.NameArg(args)
		if itemID == "" {
			itemID = a.promptChoice("Use which item?", a.consumableIDs())
			if itemID == "" {
				return false, nil
			}
		}
		if a.state.Encounter != nil {
			events, err = engine.CombatUseItem(a.state, itemID, a.rng)
		} else {
			events, err = engine.UseItem(a.state, itemID, a.rng)
		}

	case "pack", "inventory", "i":
		a.showPack()
		return false, nil

	case "map", "m":
		a.showMap()
		return false, nil

	case "travel":
		if a.state.Expedition != nil {
			nodes := engine.AdjacentNodes(a.state)
			options := make([]string, 0, len(nodes))
			for _, node := range nodes {
				options = append(options, node.Name)
			}
			choice := ui.NameArg(args)
			if choice == "" {
				choice = a.promptChoice("Travel to which room?", options)
				if choice == "" {
					return false, nil
				}
			}
			events, err = engine.TravelNode(a.state, choice, a.rng)
			break
		}
		locationID := ui.NameArg(args)
		if locationID == "" {
			locationID = a.promptChoice("Travel to which location?", a.locationIDs())
			if locationID == "" {
				return false, nil
			}
		}
		events, err = engine.Travel(a.state, locationID)

	case "shop":
		a.showShop()
		return false, nil

	case "buy":
		itemID := ui.NameArg(args)
		if itemID == "" {
			itemID = a.promptChoice("Buy which item?", a.shopItemIDs())
			if itemID == "" {
				return false, nil
			}
		}
		events, err = engine.BuyItem(a.state, itemID)

	case "sell":
		itemID := ui.NameArg(args)
		if itemID == "" {
			itemID = a.promptChoice("Sell which item?", a.sellableIDs())
			if itemID == "" {
				return false, nil
			}
		}
		events, err = engine.SellItem(a.state, itemID)

	case "inn":
		events, err = engine.InnRest(a.state)

	case "equip":
		itemID := ui.NameArg(args)
		if itemID == "" {
			itemID = a.promptChoice("Equip which item?", a.equipmentIDs())
			if itemID == "" {
				return false, nil
			}
		}
		events, err = engine.EquipItem(a.state, itemID)

	case "unequip":
		slot := ui.NameArg(args)
		if slot == "" {
			slot = a.promptChoice("Unequip which slot?", a.equippedSlots())
			if slot == "" {
				return false, nil
			}
		}
		events, err = engine.UnequipItem(a.state, slot)

	case "quest":
		a.showQuest()
		return false, nil

	case "skills", "skill", "k":
		a.showSkills()
		return false, nil

	case "unlock", "learn":
		if len(args) == 0 {
			return false, errors.New("usage: unlock <skill_id>")
		}
		events, err = engine.UnlockSkill(a.state, args[0])

	case "mastery":
		if len(args) == 0 {
			return false, errors.New("usage: mastery <skill_id>")
		}
		events, err = engine.UpgradeMastery(a.state, args[0])

	case "respec":
		events, err = engine.RespecSkills(a.state)

	case "arcana":
		if a.dev {
			fmt.Fprintln(a.out, c("The Arcane Console is already open.", dim))
		} else {
			a.dev = true
			fmt.Fprintln(a.out, cs("The sealed pages open. The Arcane Console is yours.", bold, magenta))
		}
		return false, nil

	case "lock":
		a.dev = false
		fmt.Fprintln(a.out, c("The Arcane Console closes.", dim))
		return false, nil

	case "set":
		if err := a.requireDev(); err != nil {
			return false, err
		}
		if len(args) < 2 {
			return false, errors.New("usage: set <path> <value>")
		}
		if err := engine.DevSet(a.state, args[0], strings.Join(args[1:], " ")); err != nil {
			return false, err
		}
		if err := a.store.Save(a.state); err != nil {
			return false, fmt.Errorf("auto-save failed: %w", err)
		}
		fmt.Fprintln(a.out, c("Set "+args[0]+".", green))
		return false, nil

	case "grant":
		if err := a.requireDev(); err != nil {
			return false, err
		}
		if len(args) == 0 {
			return false, errors.New("usage: grant <item_id> [qty]")
		}
		qty, parseErr := intArg(args[1:], 1, "grant expects an integer qty")
		if parseErr != nil {
			return false, parseErr
		}
		events, err = engine.DevGrant(a.state, args[0], qty)

	case "spawn":
		if err := a.requireDev(); err != nil {
			return false, err
		}
		if len(args) == 0 {
			return false, errors.New("usage: spawn <enemy_id>")
		}
		events, err = engine.DevSpawn(a.state, args[0], a.rng)

	case "heal":
		if err := a.requireDev(); err != nil {
			return false, err
		}
		events = engine.DevHeal(a.state)

	case "xp":
		if err := a.requireDev(); err != nil {
			return false, err
		}
		n, parseErr := intArg(args, 1, "xp expects an integer amount")
		if parseErr != nil {
			return false, parseErr
		}
		events = engine.DevXP(a.state, n)

	case "gold":
		if err := a.requireDev(); err != nil {
			return false, err
		}
		n, parseErr := intArg(args, 1, "gold expects an integer amount")
		if parseErr != nil {
			return false, parseErr
		}
		events = engine.DevGold(a.state, n)

	case "save", "exit", "quit":
		quit := cmd != "save"
		if err := a.store.Save(a.state); err != nil {
			return quit, fmt.Errorf("save failed: %w", err)
		}
		if quit {
			fmt.Fprintln(a.out, c("Game saved. Goodbye.", green))
		} else {
			fmt.Fprintln(a.out, c("Game saved.", green))
		}
		return quit, nil

	default:
		return false, fmt.Errorf("unknown command %q; type 'help' for available commands", cmd)
	}

	if err != nil {
		return false, err
	}
	return false, a.handle(events)
}

func combatAllowed(cmd string) bool {
	switch cmd {
	case "attack", "a", "defend", "d", "flee", "f", "use",
		"status", "help", "?", "pack", "inventory", "i",
		"save", "exit", "quit", "arcana", "lock":
		return true
	default:
		return false
	}
}

func (a *App) showCombatStatus() {
	enc := a.state.Encounter
	if enc == nil {
		RenderHUD(a.out, a.state)
		return
	}
	fmt.Fprintf(a.out, "%s  %s\n", cs(enc.EnemyName, bold, red), c("round "+strconv.Itoa(enc.Round), dim))
	fmt.Fprintf(a.out, "  Enemy HP %d/%d  ", enc.EnemyHP, enc.EnemyMaxHP)
	fmt.Fprintln(a.out, c(intentTextCLI(enc.Intent), yellow))
	if len(enc.EnemyStatus) > 0 {
		fmt.Fprintf(a.out, "  Enemy effects: %s\n", statusTextCLI(enc.EnemyStatus))
	}
	if len(enc.PlayerStatus) > 0 {
		fmt.Fprintf(a.out, "  Your effects: %s\n", statusTextCLI(enc.PlayerStatus))
	}
	RenderHP(a.out, a.state)
}

func intentTextCLI(intent engine.Intent) string {
	if intent.MinDamage > 0 || intent.MaxDamage > 0 {
		return fmt.Sprintf("Intent: %s (%d-%d)", intent.Label, intent.MinDamage, intent.MaxDamage)
	}
	return "Intent: " + intent.Label
}

func statusTextCLI(list []engine.StatusInstance) string {
	parts := make([]string, 0, len(list))
	for _, s := range list {
		parts = append(parts, fmt.Sprintf("%s x%d (%dt)", s.ID, s.Stacks, s.Turns))
	}
	return strings.Join(parts, ", ")
}

func intArg(args []string, fallback int, message string) (int, error) {
	if len(args) == 0 {
		return fallback, nil
	}
	n, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, errors.New(message)
	}
	return n, nil
}

func (a *App) requireDev() error {
	if a.dev {
		return nil
	}
	return errors.New("the Arcane Console is sealed; type 'arcana' first")
}

func (a *App) showMap() {
	exp := a.state.Expedition
	if exp == nil {
		fmt.Fprintln(a.out, c("No expedition yet. Use 'explore' to begin.", dim))
		return
	}

	summary := engine.ExpeditionSummaryOf(exp)
	fmt.Fprintf(a.out, "%s  %s\n", cs("Expedition", bold, cyan), c(fmt.Sprintf("danger %d", summary.Danger), yellow))
	fmt.Fprintf(a.out, "  explored %d/%d · chests %d/%d · shrines %d/%d · quests %d/%d\n",
		summary.Visited, summary.Total, summary.ChestsCleared, summary.Chests,
		summary.ShrinesCleared, summary.Shrines, summary.QuestsCleared, summary.Quests)

	visible := engine.VisibleNodes(exp)
	for _, row := range engine.ExpeditionMap(exp) {
		var b strings.Builder
		for _, node := range row {
			switch {
			case node == nil:
				b.WriteString("  ")
			case node.ID == exp.Current:
				b.WriteString(cs(ui.ActiveGlyphs.Current+" ", bold, cyan))
			case node.Visited:
				b.WriteString(c(ui.NodeGlyph(node.Kind)+" ", nodeColor(node.Kind)))
			case visible[node.ID]:
				b.WriteString(c(ui.ActiveGlyphs.Unknown+" ", dim))
			default:
				b.WriteString("  ")
			}
		}
		fmt.Fprintln(a.out, strings.TrimRight(b.String(), " "))
	}

	fmt.Fprintln(a.out, c(ui.MapLegend(), dim))
	fmt.Fprintln(a.out, cs("Exits:", bold, cyan))
	for i, node := range engine.AdjacentNodes(a.state) {
		fmt.Fprintf(a.out, "  %d) %s (%s)\n", i+1, node.Name, node.Kind)
	}
	fmt.Fprintln(a.out, c("travel <name> to move.", dim))
}

func nodeColor(kind string) color {
	switch kind {
	case engine.NodeVillage:
		return yellow
	case engine.NodeWild:
		return green
	case engine.NodeChest:
		return magenta
	case engine.NodeQuest, engine.NodeShrine:
		return cyan
	case engine.NodeBoss:
		return red
	default:
		return dim
	}
}

func (a *App) showPack() {
	p := a.state.Player
	fmt.Fprintf(a.out, "%s  %s\n", cs("Pack & Gear", bold, cyan), c(strconv.Itoa(p.Gold)+" gold", yellow))

	weapon, armor := "none", "none"
	if item, ok := engine.EquippedItem(&p, engine.SlotWeapon); ok {
		weapon = item.Name
	}
	if item, ok := engine.EquippedItem(&p, engine.SlotArmor); ok {
		armor = item.Name
	}
	fmt.Fprintf(a.out, "Weapon: %s | Armor: %s\n", weapon, armor)

	if len(p.Inventory) == 0 {
		fmt.Fprintln(a.out, c("(empty)", dim))
		return
	}
	keys := make([]string, 0, len(p.Inventory))
	for id := range p.Inventory {
		keys = append(keys, id)
	}
	sort.Strings(keys)
	for _, id := range keys {
		item := engine.Items[id]
		name := item.Name
		if name == "" {
			name = id
		}
		fmt.Fprintf(a.out, "  %-24s x%-3d %3dg\n", name, p.Inventory[id], item.Price)
	}
}

func (a *App) showShop() {
	stock := engine.ShopStock(a.state)
	if stock == nil {
		fmt.Fprintln(a.out, c("There is no shop here.", yellow))
		return
	}
	fmt.Fprintf(a.out, "%s  %s  %s\n",
		cs("Shop", bold, cyan),
		c("gold "+strconv.Itoa(a.state.Player.Gold), yellow),
		c("restock in "+strconv.Itoa(engine.RestockIn(a.state)), dim),
	)
	for _, id := range stock {
		item := engine.Items[id]
		fmt.Fprintf(a.out, "  %-24s %3d gold\n", item.Name, item.Price)
	}
}

func (a *App) showSkills() {
	p := a.state.Player
	fmt.Fprintf(a.out, "%s  %s\n", cs("Skill Tree", bold, cyan),
		c(fmt.Sprintf("points %d · gold %d", p.SkillPoints, p.Gold), yellow))
	for _, branch := range engine.SkillBranchOrder {
		fmt.Fprintln(a.out, cs(branch, bold, magenta))
		for _, skill := range engine.SkillsByBranch(branch) {
			prog := p.Skills[skill.ID]
			line := fmt.Sprintf("  %-20s %-7s %d/%d", skill.Name, skill.Kind, prog.Rank, skill.MaxRank)
			if skill.Kind == engine.SkillActive {
				line += fmt.Sprintf("  mastery %d/%d", prog.Mastery, skill.MasteryMax)
			}
			fmt.Fprintln(a.out, c(line, dim))
		}
	}
}

func (a *App) showQuest() {
	q, progress, target := engine.ActiveQuest(a.state)
	fmt.Fprintf(a.out, "%s %s (%d/%d)\n", cs("Bounty:", bold, cyan), q.Name, progress, target)
	fmt.Fprintf(a.out, "  %s\n", q.Description)
	fmt.Fprintf(a.out, "  Reward: %d gold, %d XP\n", q.RewardGold+q.RewardGoldPer*a.state.Meta.QuestsCompleted, q.RewardXP+q.RewardXPPer*a.state.Meta.QuestsCompleted)
}

// promptChoice prints numbered options and, in the REPL, reads a selection.
func (a *App) promptChoice(title string, options []string) string {
	if len(options) == 0 {
		fmt.Fprintln(a.out, c("Nothing available.", dim))
		return ""
	}

	fmt.Fprintln(a.out, cs(title, bold, cyan))
	for i, id := range options {
		label := id
		if item, ok := engine.Items[id]; ok {
			label = fmt.Sprintf("%s (%s)", item.Name, id)
		} else if loc, ok := engine.Locations[id]; ok {
			label = loc.Name
		}
		fmt.Fprintf(a.out, "  %d) %s\n", i+1, label)
	}

	if !a.interactive || a.scanner == nil {
		fmt.Fprintln(a.out, c("Pass a name or ID to choose directly.", dim))
		return ""
	}

	fmt.Fprint(a.out, "> ")
	if !a.scanner.Scan() {
		return ""
	}
	raw := strings.TrimSpace(a.scanner.Text())
	if raw == "" {
		return ""
	}
	if n, err := strconv.Atoi(raw); err == nil {
		if n >= 1 && n <= len(options) {
			return options[n-1]
		}
		return ""
	}
	return raw
}

func (a *App) inventoryIDs() []string {
	ids := make([]string, 0, len(a.state.Player.Inventory))
	for id := range a.state.Player.Inventory {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (a *App) consumableIDs() []string {
	out := []string{}
	for _, id := range a.inventoryIDs() {
		item := engine.Items[id]
		if item.HPMax > 0 || item.SPMax > 0 {
			out = append(out, id)
		}
	}
	return out
}

func (a *App) equipmentIDs() []string {
	out := []string{}
	for _, id := range a.inventoryIDs() {
		if engine.Items[id].Slot != "" {
			out = append(out, id)
		}
	}
	return out
}

func (a *App) sellableIDs() []string {
	out := []string{}
	for _, id := range a.inventoryIDs() {
		if engine.Items[id].Price > 0 {
			out = append(out, id)
		}
	}
	return out
}

func (a *App) locationIDs() []string {
	return append([]string{}, engine.LocationOrder...)
}

func (a *App) shopItemIDs() []string {
	return engine.ShopStock(a.state)
}

func (a *App) equippedSlots() []string {
	out := []string{}
	if a.state.Player.Weapon != "" {
		out = append(out, engine.SlotWeapon)
	}
	if a.state.Player.Armor != "" {
		out = append(out, engine.SlotArmor)
	}
	return out
}

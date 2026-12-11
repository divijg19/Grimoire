package cli

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/divijg19/Grimoire/internal/engine"
)

func (a *App) handle(events engine.Events, err error) {
	if err != nil {
		fmt.Fprintln(a.out, cs("Error: "+err.Error(), bold, red))
		return
	}

	for _, e := range events {
		a.renderEvent(e)
	}

	RenderHP(a.out, a.state)
	if a.state.Encounter != nil {
		fmt.Fprintln(a.out, c("Combat active: attack, defend, flee, use <item>.", yellow))
	}
	if saveErr := a.store.Save(a.state); saveErr != nil {
		fmt.Fprintln(a.out, cs("Error: auto-save failed: "+saveErr.Error(), bold, red))
	}
}

func (a *App) renderEvent(e engine.Event) {
	switch ev := e.(type) {

	case engine.ExplorationResult:
		switch ev.Kind {
		case "treasure":
			fmt.Fprintln(a.out, cs("You uncover a hidden treasure cache.", bold, yellow))
		case "item":
			fmt.Fprintln(a.out, c("You find a useful item.", cyan))
		case "gold":
			fmt.Fprintln(a.out, c("You discover scattered gold.", yellow))
		default:
			fmt.Fprintln(a.out, c("The path yields nothing this time.", dim))
		}

	case engine.EncounterStarted:
		name := ev.Name
		if name == "" {
			name = prettyID(ev.EnemyID)
		}
		fmt.Fprintln(a.out, cs(fmt.Sprintf("You encountered a %s.", name), bold, yellow))

	case engine.DamageDealt:
		if ev.Target == "player" {
			fmt.Fprintln(a.out, c(fmt.Sprintf("You took %d damage (%d HP left).", ev.Amount, ev.HPLeft), red))
		} else {
			fmt.Fprintln(a.out, c(fmt.Sprintf("You dealt %d damage (%d HP left).", ev.Amount, ev.HPLeft), green))
		}

	case engine.EnemyDefeated:
		fmt.Fprintln(a.out, c(fmt.Sprintf("Enemy defeated! +%d XP, +%d gold.", ev.XP, ev.Gold), green))

	case engine.PlayerDefeated:
		fmt.Fprintln(a.out, cs("You were defeated.", bold, red))

	case engine.PlayerRespawned:
		fmt.Fprintln(a.out, cs(fmt.Sprintf(
			"You wake in the Starting Village, %d gold lighter.", ev.GoldLost,
		), bold, yellow))

	case engine.LevelUp:
		fmt.Fprintln(a.out, cs(fmt.Sprintf("Level up! Level %d. Max HP %d.", ev.NewLevel, ev.NewMaxHP), bold, magenta))

	case engine.XPGained:
		fmt.Fprintln(a.out, c(fmt.Sprintf("+%d XP.", ev.Amount), cyan))

	case engine.ItemAdded:
		fmt.Fprintln(a.out, c(fmt.Sprintf("Obtained %s x%d.", itemName(ev.ItemID), ev.Count), cyan))

	case engine.ItemRemoved:
		fmt.Fprintln(a.out, c(fmt.Sprintf("Used %s x%d.", itemName(ev.ItemID), ev.Count), dim))

	case engine.GoldGained:
		fmt.Fprintln(a.out, c(fmt.Sprintf("Gained %d gold.", ev.Amount), yellow))

	case engine.SPSpent:
		fmt.Fprintln(a.out, c(fmt.Sprintf("Spent %d SP.", ev.Amount), magenta))

	case engine.HPRestored:
		fmt.Fprintln(a.out, c(fmt.Sprintf("Restored %d HP.", ev.Amount), green))

	case engine.SPRestored:
		fmt.Fprintln(a.out, c(fmt.Sprintf("Restored %d SP.", ev.Amount), magenta))

	case engine.Traveled:
		fmt.Fprintln(a.out, cs(fmt.Sprintf("You travel to %s.", ev.Name), bold, cyan))

	case engine.ExpeditionStarted:
		fmt.Fprintln(a.out, cs(fmt.Sprintf("Expedition: %d rooms, danger %d.", ev.Nodes, ev.Danger), bold, cyan))

	case engine.ExpeditionCompleted:
		fmt.Fprintln(a.out, cs(fmt.Sprintf("Expedition complete! +%d gold, +%d XP.", ev.RewardGold, ev.RewardXP), bold, green))

	case engine.NodeCleared:
		fmt.Fprintln(a.out, c(fmt.Sprintf("Cleared %s (%s).", ev.Name, ev.Kind), dim))

	case engine.ItemPurchased:
		fmt.Fprintln(a.out, c(fmt.Sprintf("Bought %s for %d gold.", itemName(ev.ItemID), ev.Price), green))

	case engine.ItemSold:
		fmt.Fprintln(a.out, c(fmt.Sprintf("Sold %s for %d gold.", itemName(ev.ItemID), ev.Price), yellow))

	case engine.ItemDropped:
		fmt.Fprintln(a.out, c(fmt.Sprintf("Dropped %s x%d.", itemName(ev.ItemID), ev.Count), dim))

	case engine.InnRested:
		fmt.Fprintln(a.out, c(fmt.Sprintf("You rest at the inn for %d gold.", ev.Cost), green))

	case engine.ItemEquipped:
		if ev.Replaced != "" {
			fmt.Fprintln(a.out, c(fmt.Sprintf("Equipped %s (returned %s to the bag).", itemName(ev.ItemID), itemName(ev.Replaced)), green))
		} else {
			fmt.Fprintln(a.out, c(fmt.Sprintf("Equipped %s.", itemName(ev.ItemID)), green))
		}

	case engine.ItemUnequipped:
		fmt.Fprintln(a.out, c(fmt.Sprintf("Unequipped %s.", itemName(ev.ItemID)), dim))

	case engine.QuestCompleted:
		fmt.Fprintln(a.out, cs(fmt.Sprintf(
			"Bounty complete: %s! +%d gold, +%d XP.", ev.Name, ev.RewardGold, ev.RewardXP,
		), bold, magenta))

	case engine.StatusApplied:
		who := "You"
		if ev.Target == "enemy" {
			who = "Enemy"
		}
		fmt.Fprintln(a.out, c(fmt.Sprintf("%s gained %s x%d (%d turns).", who, prettyID(ev.StatusID), ev.Stacks, ev.Turns), cyan))

	case engine.StatusTicked:
		who := "You"
		if ev.Target == "enemy" {
			who = "Enemy"
		}
		if ev.Damage > 0 {
			fmt.Fprintln(a.out, c(fmt.Sprintf("%s took %d %s damage.", who, ev.Damage, prettyID(ev.StatusID)), yellow))
		} else {
			fmt.Fprintln(a.out, c(fmt.Sprintf("%s recovered %d HP from %s.", who, ev.Heal, prettyID(ev.StatusID)), green))
		}

	case engine.Fled:
		fmt.Fprintln(a.out, c("You escaped the encounter.", dim))

	case engine.FleeFailed:
		fmt.Fprintln(a.out, c(fmt.Sprintf("You failed to flee (%d%% chance).", ev.Chance), yellow))

	case engine.EncounterTimedOut:
		fmt.Fprintln(a.out, c("The fight drags on; you disengage.", yellow))

	case engine.SkillPointGained:
		fmt.Fprintln(a.out, c(fmt.Sprintf("+%d skill point(s).", ev.Amount), cyan))

	case engine.SkillUsed:
		fmt.Fprintln(a.out, c(fmt.Sprintf("Cast %s (%d SP).", ev.Name, ev.Cost), magenta))

	case engine.SkillUnlocked:
		fmt.Fprintln(a.out, c(fmt.Sprintf("%s is now rank %d.", ev.Name, ev.Rank), green))

	case engine.MasteryUpgraded:
		fmt.Fprintln(a.out, c(fmt.Sprintf("%s mastery is now %d.", ev.Name, ev.Mastery), green))

	case engine.SkillsRespecced:
		fmt.Fprintln(a.out, c(fmt.Sprintf("Respec: +%d points for %d gold.", ev.Points, ev.Gold), cyan))
	}
}

func itemName(itemID string) string {
	if item, ok := engine.Items[engine.NormalizeItemID(itemID)]; ok {
		return item.Name
	}
	return prettyID(itemID)
}

func prettyID(id string) string {
	words := strings.Fields(strings.ReplaceAll(strings.ReplaceAll(id, "_", " "), "-", " "))
	for i, w := range words {
		runes := []rune(strings.ToLower(w))
		if len(runes) > 0 {
			runes[0] = unicode.ToUpper(runes[0])
		}
		words[i] = string(runes)
	}
	return strings.Join(words, " ")
}

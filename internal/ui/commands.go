// Package ui holds command metadata shared by the CLI and TUI frontends.
package ui

import "strings"

// Command describes one user-facing command.
type Command struct {
	Name     string
	Args     string
	Help     string
	Category string
}

// Usage returns the command invocation, including arguments.
func (c Command) Usage() string {
	if c.Args == "" {
		return c.Name
	}
	return c.Name + " " + c.Args
}

// CategoryOrder is the canonical help grouping.
var CategoryOrder = []string{
	"Movement",
	"Combat",
	"Inventory",
	"Progression",
	"World",
	"System",
	"Arcane",
}

// Commands is the canonical command list.
var Commands = []Command{
	{Name: "explore", Help: "Resolve this place or step into the unknown", Category: "Movement"},
	{Name: "travel", Args: "[place]", Help: "Move to an adjacent place or open the map", Category: "Movement"},
	{Name: "map", Help: "Open the expedition map", Category: "Movement"},

	{Name: "attack", Help: "Attack in the current encounter", Category: "Combat"},
	{Name: "defend", Help: "Halve the next hit and restore SP", Category: "Combat"},
	{Name: "flee", Help: "Try to escape the encounter", Category: "Combat"},
	{Name: "hunt", Args: "[extra_sp]", Help: "Hunt here; stake extra SP for tougher prey", Category: "Combat"},

	{Name: "pack", Help: "Open the pack and inventory (TUI: i)", Category: "Inventory"},
	{Name: "use", Args: "<item_id>", Help: "Use an item", Category: "Inventory"},
	{Name: "equip", Args: "<item_id>", Help: "Equip a weapon or armor", Category: "Inventory"},
	{Name: "unequip", Args: "<slot>", Help: "Return weapon/armor to the bag", Category: "Inventory"},
	{Name: "buy", Args: "<item_id>", Help: "Buy one item", Category: "Inventory"},
	{Name: "sell", Args: "<item_id>", Help: "Sell one item for half price", Category: "Inventory"},

	{Name: "skills", Help: "Open the skill tree (TUI: k)", Category: "Progression"},
	{Name: "unlock", Args: "<skill_id>", Help: "Spend a point on a skill", Category: "Progression"},
	{Name: "mastery", Args: "<skill_id>", Help: "Improve an active move's mastery", Category: "Progression"},
	{Name: "respec", Help: "Refund the tree for gold", Category: "Progression"},
	{Name: "quest", Help: "Show the active bounty", Category: "Progression"},

	{Name: "status", Help: "Show the full HUD", Category: "World"},
	{Name: "shop", Help: "Show the local shop stock", Category: "World"},
	{Name: "inn", Help: "Pay for a full rest", Category: "World"},
	{Name: "rest", Args: "[sp]", Help: "Convert SP into HP", Category: "World"},

	{Name: "help", Args: "[topic]", Help: "Show this help", Category: "System"},
	{Name: "save", Help: "Save game", Category: "System"},
	{Name: "theme", Args: "[name]", Help: "Switch the TUI theme", Category: "System"},
	{Name: "exit / quit", Help: "Save and exit", Category: "System"},

	{Name: "arcana", Help: "Open the Arcane Console", Category: "Arcane"},
}

// DevCommands is the Arcane Console command list.
var DevCommands = []Command{
	{Name: "set", Args: "<path> <value>", Help: "Set a state field, e.g. player.hp 50", Category: "Arcane"},
	{Name: "grant", Args: "<item> [qty]", Help: "Add items", Category: "Arcane"},
	{Name: "spawn", Args: "<enemy>", Help: "Fight an enemy immediately", Category: "Arcane"},
	{Name: "heal", Help: "Restore full HP", Category: "Arcane"},
	{Name: "xp", Args: "<n>", Help: "Grant XP", Category: "Arcane"},
	{Name: "gold", Args: "<n>", Help: "Grant gold", Category: "Arcane"},
	{Name: "lock", Help: "Close the console", Category: "Arcane"},
}

// Section is one help group.
type Section struct {
	Name     string
	Commands []Command
}

// Sections returns the visible commands grouped in canonical order.
func Sections(dev bool) []Section {
	all := append([]Command{}, Commands...)
	if dev {
		all = append(all, DevCommands...)
	}

	sections := make([]Section, 0, len(CategoryOrder))
	for _, category := range CategoryOrder {
		group := Section{Name: category}
		for _, cmd := range all {
			if cmd.Category == category {
				group.Commands = append(group.Commands, cmd)
			}
		}
		if len(group.Commands) > 0 {
			sections = append(sections, group)
		}
	}
	return sections
}

// SectionMatches reports whether a help topic selects the section.
func SectionMatches(s Section, topic string) bool {
	topic = strings.ToLower(strings.TrimSpace(topic))
	if topic == "" {
		return true
	}
	if strings.Contains(strings.ToLower(s.Name), topic) {
		return true
	}
	for _, cmd := range s.Commands {
		if strings.Contains(strings.ToLower(cmd.Name), topic) {
			return true
		}
	}
	return false
}

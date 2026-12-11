package ui

import "testing"

func TestSections_GroupEveryCommandOnce(t *testing.T) {
	seen := map[string]int{}
	for _, section := range Sections(true) {
		for _, cmd := range section.Commands {
			seen[cmd.Name]++
		}
	}
	for _, cmd := range append(append([]Command{}, Commands...), DevCommands...) {
		if seen[cmd.Name] != 1 {
			t.Fatalf("command %q appears %d times in help", cmd.Name, seen[cmd.Name])
		}
	}

	devOnly := map[string]bool{}
	for _, cmd := range DevCommands {
		devOnly[cmd.Name] = true
	}
	for _, section := range Sections(false) {
		for _, cmd := range section.Commands {
			if devOnly[cmd.Name] {
				t.Fatalf("dev command %q leaked into normal help", cmd.Name)
			}
		}
	}
}

func TestSections_CanonicalCategoryOrder(t *testing.T) {
	sections := Sections(true)
	last := -1
	for _, section := range sections {
		idx := -1
		for i, name := range CategoryOrder {
			if name == section.Name {
				idx = i
			}
		}
		if idx <= last {
			t.Fatalf("section %q is out of order", section.Name)
		}
		last = idx
	}
}

func TestSectionMatches(t *testing.T) {
	combat := Section{Name: "Combat", Commands: []Command{{Name: "attack"}}}
	if !SectionMatches(combat, "") || !SectionMatches(combat, "combat") || !SectionMatches(combat, "attack") {
		t.Fatalf("expected the combat section to match")
	}
	if SectionMatches(combat, "travel") {
		t.Fatalf("combat section matched travel")
	}
}

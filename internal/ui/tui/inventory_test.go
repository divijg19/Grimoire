package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/divijg19/Grimoire/internal/engine"
)

func TestInventory_FilterCategoryAndSort(t *testing.T) {
	m, _ := newCommandModel(t)
	m.state.Player.Inventory["healing_potion"] = 2
	m.state.Player.Inventory["iron_sword"] = 1
	m.state.Player.Inventory["dragon_scale"] = 4

	m.inventory.search.SetValue("potion")
	entries := m.inventory.filteredEntries(m.state)
	if len(entries) != 1 || entries[0].ID != "healing_potion" {
		t.Fatalf("search filter = %+v", entries)
	}

	m.inventory.search.SetValue("")
	m.inventory.category = invWeapons
	entries = m.inventory.filteredEntries(m.state)
	if len(entries) < 2 {
		t.Fatalf("weapon filter returned too few entries: %+v", entries)
	}
	for _, e := range entries {
		if e.Item.Slot != engine.SlotWeapon {
			t.Fatalf("weapon filter leaked %q", e.ID)
		}
	}

	m.inventory.category = invAll
	m.inventory.sortMode = invSortCount
	entries = m.inventory.filteredEntries(m.state)
	if entries[0].ID != "dragon_scale" {
		t.Fatalf("count sort first = %q, want dragon_scale", entries[0].ID)
	}

	m.inventory.sortMode = invSortValue
	entries = m.inventory.filteredEntries(m.state)
	if entries[0].ID != "dragon_scale" {
		t.Fatalf("value sort first = %q, want dragon_scale", entries[0].ID)
	}
}

func TestInventory_OpenAndClose(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30

	m.execute("i")
	if m.overlay != overlayInventory {
		t.Fatalf("i did not open the inventory overlay")
	}

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	mm := next.(model)
	if mm.overlay != overlayNone {
		t.Fatalf("esc did not close the inventory overlay")
	}
}

func TestInventory_UseEquipAndDrop(t *testing.T) {
	m, store := newCommandModel(t)
	m.state.Player.HP = 10
	m.state.Player.Inventory["healing_potion"] = 1
	m.inventory.category = invConsumables
	m.inventory.cursor = 0

	m.inventoryAction("use")
	if engine.HasItem(&m.state.Player, "healing_potion", 1) {
		t.Fatalf("potion was not consumed")
	}
	if m.state.Player.HP <= 10 {
		t.Fatalf("potion did not heal: %d", m.state.Player.HP)
	}
	if store.saves == 0 {
		t.Fatalf("inventory action did not save")
	}

	m.state.Player.Inventory["iron_sword"] = 1
	m.inventory.category = invWeapons
	m.inventory.cursor = 0
	m.inventoryAction("equip")
	if m.state.Player.Weapon != "iron_sword" {
		t.Fatalf("weapon = %q, want iron_sword", m.state.Player.Weapon)
	}

	m.inventory.category = invAll
	m.inventory.search.SetValue("torch")
	m.inventory.cursor = 0
	before := m.state.Player.Inventory["torch"]
	m.inventoryAction("drop")
	if m.inventory.confirm == nil {
		t.Fatalf("drop did not ask for confirmation")
	}
	m.resolveInventoryConfirm(true)
	if m.state.Player.Inventory["torch"] != before-1 {
		t.Fatalf("torch count = %d, want %d", m.state.Player.Inventory["torch"], before-1)
	}
}

func TestInventory_ConfirmCancel(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	m.openInventory()
	m.inventory.confirm = &confirmAction{kind: "drop", itemID: "torch", prompt: "Drop Torch?"}
	before := m.state.Player.Inventory["torch"]

	next, _ := m.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
	mm := next.(model)
	if mm.inventory.confirm != nil {
		t.Fatalf("confirm was not cancelled")
	}
	if mm.state.Player.Inventory["torch"] != before {
		t.Fatalf("cancelled drop changed inventory")
	}
}

func TestInventory_MouseWheelAndClick(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	m.openInventory()

	next, _ := m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	mm := next.(model)
	if mm.inventory.cursor == 0 {
		t.Fatalf("wheel did not move the inventory cursor")
	}

	mm.inventory.cursor = 0
	next, _ = mm.Update(tea.MouseClickMsg{X: 5, Y: 5, Button: tea.MouseLeft})
	mm = next.(model)
	if mm.inventory.cursor != 1 {
		t.Fatalf("click selected %d, want 1", mm.inventory.cursor)
	}
}

func TestInventory_RendersWithinTerminal(t *testing.T) {
	for _, size := range [][2]int{{100, 30}, {80, 24}, {60, 20}} {
		m, _ := newCommandModel(t)
		m.width, m.height = size[0], size[1]
		m.openInventory()

		out := m.renderInventoryOverlay()
		if out == "" {
			t.Fatalf("empty inventory render at %dx%d", size[0], size[1])
		}
		if w := lipgloss.Width(out); w > size[0] {
			t.Fatalf("inventory width %d exceeds terminal %d", w, size[0])
		}
		if h := lipgloss.Height(out); h > size[1] {
			t.Fatalf("inventory height %d exceeds terminal %d", h, size[1])
		}
		if !strings.Contains(out, "Pack & Gear") {
			t.Fatalf("inventory render is missing its title")
		}
	}
}

func TestInventory_SearchModeCapturesKeys(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	m.openInventory()

	next, _ := m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	mm := next.(model)
	if !mm.inventory.searching() {
		t.Fatalf("/ did not focus search")
	}

	next, _ = mm.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	mm = next.(model)
	if mm.inventory.search.Value() != "x" {
		t.Fatalf("search value = %q, want x", mm.inventory.search.Value())
	}

	next, _ = mm.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	mm = next.(model)
	if mm.inventory.searching() {
		t.Fatalf("enter did not leave search")
	}
}

package engine

import "fmt"

// Equipment slots.
const (
	SlotWeapon = "weapon"
	SlotArmor  = "armor"
)

// EquippedItem returns the item equipped in a slot, if any.
func EquippedItem(p *Player, slot string) (Item, bool) {
	var id string
	switch slot {
	case SlotWeapon:
		id = p.Weapon
	case SlotArmor:
		id = p.Armor
	default:
		return Item{}, false
	}
	if id == "" {
		return Item{}, false
	}
	item, ok := Items[id]
	return item, ok
}

// EquipmentAttack returns the weapon attack bonus.
func EquipmentAttack(p *Player) int {
	if item, ok := EquippedItem(p, SlotWeapon); ok {
		return item.Attack
	}
	return 0
}

// EquipmentDefense returns the armor defense bonus.
func EquipmentDefense(p *Player) int {
	if item, ok := EquippedItem(p, SlotArmor); ok {
		return item.Defense
	}
	return 0
}

// NormalizeEquipment clears equipped IDs that are unknown or in the wrong slot.
func (p *Player) NormalizeEquipment() {
	if item, ok := Items[p.Weapon]; !ok || item.Slot != SlotWeapon {
		p.Weapon = ""
	}
	if item, ok := Items[p.Armor]; !ok || item.Slot != SlotArmor {
		p.Armor = ""
	}
}

// EquipItem moves an item from the inventory into its slot.
func EquipItem(state *State, itemID string) (Events, error) {
	itemID = NormalizeItemID(itemID)
	item, ok := Items[itemID]
	if !ok {
		return nil, fmt.Errorf("unknown item %q", itemID)
	}
	if item.Slot == "" {
		return nil, fmt.Errorf("%s is not equipment", item.Name)
	}
	if !HasItem(&state.Player, itemID, 1) {
		return nil, fmt.Errorf("%s is not in the inventory", item.Name)
	}

	replaced := ""
	switch item.Slot {
	case SlotWeapon:
		replaced = state.Player.Weapon
	case SlotArmor:
		replaced = state.Player.Armor
	}

	RemoveItem(&state.Player, itemID, 1)
	if replaced != "" {
		AddItem(&state.Player, replaced, 1)
	}

	switch item.Slot {
	case SlotWeapon:
		state.Player.Weapon = itemID
	case SlotArmor:
		state.Player.Armor = itemID
	}
	state.Meta.CommandCount++

	return Events{ItemEquipped{ItemID: itemID, Slot: item.Slot, Replaced: replaced}}, nil
}

// DropItem discards one item from the inventory.
func DropItem(state *State, itemID string) (Events, error) {
	itemID = NormalizeItemID(itemID)
	if itemID == "" {
		return nil, fmt.Errorf("invalid item id")
	}
	if !HasItem(&state.Player, itemID, 1) {
		return nil, fmt.Errorf("%s is not in the inventory", itemID)
	}
	RemoveItem(&state.Player, itemID, 1)
	state.Meta.CommandCount++
	return Events{ItemDropped{ItemID: itemID, Count: 1}}, nil
}

// UnequipItem returns equipped gear to the inventory.
func UnequipItem(state *State, slot string) (Events, error) {
	slot = NormalizeID(slot)
	item, ok := EquippedItem(&state.Player, slot)
	if !ok {
		return nil, fmt.Errorf("nothing equipped in %s", slot)
	}

	switch slot {
	case SlotWeapon:
		state.Player.Weapon = ""
	case SlotArmor:
		state.Player.Armor = ""
	}
	AddItem(&state.Player, item.ID, 1)
	state.Meta.CommandCount++

	return Events{ItemUnequipped{ItemID: item.ID, Slot: slot}}, nil
}

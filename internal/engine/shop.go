package engine

import (
	"errors"
	"fmt"
)

// InnSPRestore is how much SP an inn visit adds on top of a full heal.
const InnSPRestore = 10

var shopConsumables = []string{"bread", "healing_potion", "elixir", "torch"}

var shopRotation = []string{
	"rusty_dagger",
	"bone_shield",
	"iron_sword",
	"leather_armor",
	"greater_healing_potion",
	"essence_shard",
	"troll_hide",
	"tome_of_insight",
}

// ShopStock returns the current deterministic stock for the location.
// Stock rotates every RestockInterval world commands.
func ShopStock(state *State) []string {
	loc := GetLocation(state.Meta.Location)
	if !loc.Shop {
		return nil
	}

	rotation := (state.Meta.CommandCount / RestockInterval) % len(shopRotation)
	stock := make([]string, 0, len(shopConsumables)+3)
	stock = append(stock, shopConsumables...)
	for i := 0; i < 3; i++ {
		stock = append(stock, shopRotation[(rotation+i)%len(shopRotation)])
	}
	return dedupeStrings(stock)
}

// RestockIn returns how many world commands remain before the next restock.
func RestockIn(state *State) int {
	return RestockInterval - state.Meta.CommandCount%RestockInterval
}

// BuyItem purchases one item from the current shop stock.
func BuyItem(state *State, itemID string) (Events, error) {
	itemID = NormalizeItemID(itemID)
	stock := ShopStock(state)
	if !containsString(stock, itemID) {
		return nil, fmt.Errorf("%s is not in stock", itemID)
	}
	item, ok := Items[itemID]
	if !ok {
		return nil, fmt.Errorf("unknown item %q", itemID)
	}
	if state.Player.Gold < item.Price {
		return nil, errors.New("not enough gold")
	}

	state.Player.Gold -= item.Price
	state.Meta.CommandCount++

	events := make(Events, 0, 2)
	events = append(events, ItemPurchased{ItemID: itemID, Price: item.Price})
	events = append(events, GainItem(state, itemID, 1)...)
	return events, nil
}

// SellItem sells one inventory item for half its price.
func SellItem(state *State, itemID string) (Events, error) {
	loc := GetLocation(state.Meta.Location)
	if !loc.Shop {
		return nil, fmt.Errorf("there is no shop in %s", loc.Name)
	}

	itemID = NormalizeItemID(itemID)
	item, ok := Items[itemID]
	if !ok {
		return nil, fmt.Errorf("unknown item %q", itemID)
	}
	if !HasItem(&state.Player, itemID, 1) {
		return nil, fmt.Errorf("%s is not in the inventory", item.Name)
	}

	price := max(1, item.Price/2)
	RemoveItem(&state.Player, itemID, 1)
	state.Meta.CommandCount++

	events := make(Events, 0, 2)
	events = append(events, ItemSold{ItemID: itemID, Price: price})
	events = append(events, GainGold(state, price)...)
	return events, nil
}

// InnRest fully heals HP and tops up SP for a fixed gold cost.
func InnRest(state *State) (Events, error) {
	loc := GetLocation(state.Meta.Location)
	if !loc.Inn {
		return nil, fmt.Errorf("there is no inn in %s", loc.Name)
	}
	if state.Player.Gold < InnCost {
		return nil, fmt.Errorf("the inn costs %d gold", InnCost)
	}

	hpBefore := state.Player.HP
	state.Player.Gold -= InnCost
	state.Player.HP = state.Player.MaxHP
	state.Player.SP = min(state.Player.MaxSP, state.Player.SP+InnSPRestore)
	state.Meta.CommandCount++

	events := Events{InnRested{Cost: InnCost}}
	if healed := state.Player.HP - hpBefore; healed > 0 {
		events = append(events, HPRestored{Amount: healed})
	}
	events = append(events, SPRestored{Amount: InnSPRestore})
	return events, nil
}

func containsString(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func dedupeStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

package engine

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// DevSet sets a state field by dotted path, e.g. player.hp or meta.location.
// Supported leaf kinds are int, string and bool.
func DevSet(state *State, path, raw string) error {
	parts := strings.Split(strings.TrimSpace(path), ".")
	if len(parts) == 0 || parts[0] == "" {
		return fmt.Errorf("empty path")
	}

	v := reflect.ValueOf(state).Elem()
	for _, part := range parts {
		for v.Kind() == reflect.Pointer {
			if v.IsNil() {
				return fmt.Errorf("nil pointer at %q", part)
			}
			v = v.Elem()
		}
		if v.Kind() != reflect.Struct {
			return fmt.Errorf("path %q does not resolve to a struct field", path)
		}
		field, ok := findField(v, part)
		if !ok {
			return fmt.Errorf("unknown field %q in %s", part, v.Type().Name())
		}
		v = field
	}

	switch v.Kind() {
	case reflect.Int:
		n, err := strconv.Atoi(raw)
		if err != nil {
			return fmt.Errorf("%s expects an integer: %w", path, err)
		}
		v.SetInt(int64(n))
	case reflect.String:
		v.SetString(raw)
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return fmt.Errorf("%s expects a boolean: %w", path, err)
		}
		v.SetBool(b)
	default:
		return fmt.Errorf("%s has unsupported type %s", path, v.Kind())
	}

	state.Normalize()
	return nil
}

func findField(v reflect.Value, name string) (reflect.Value, bool) {
	t := v.Type()
	want := normalizeFieldName(name)
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		jsonName := strings.Split(f.Tag.Get("json"), ",")[0]
		if normalizeFieldName(f.Name) == want || (jsonName != "" && normalizeFieldName(jsonName) == want) {
			return v.Field(i), true
		}
	}
	return reflect.Value{}, false
}

func normalizeFieldName(s string) string {
	return strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), "_", "")
}

// DevGrant gives items directly.
func DevGrant(state *State, itemID string, qty int) (Events, error) {
	itemID = NormalizeItemID(itemID)
	if _, ok := Items[itemID]; !ok {
		return nil, fmt.Errorf("unknown item %q", itemID)
	}
	if qty <= 0 {
		qty = 1
	}
	return GainItem(state, itemID, qty), nil
}

// DevSpawn immediately fights a scaled copy of an enemy.
func DevSpawn(state *State, enemyID string, rng RNG) (Events, error) {
	enemyID = NormalizeID(enemyID)
	enemy, ok := Enemies[enemyID]
	if !ok {
		return nil, fmt.Errorf("unknown enemy %q", enemyID)
	}
	return BeginEncounter(state, enemy, rng, 1)
}

// DevHeal restores the player to full HP.
func DevHeal(state *State) Events {
	before := state.Player.HP
	state.Player.HP = state.Player.MaxHP
	if healed := state.Player.HP - before; healed > 0 {
		return Events{HPRestored{Amount: healed}}
	}
	return nil
}

// DevXP grants XP.
func DevXP(state *State, amount int) Events {
	return GrantXP(state, amount)
}

// DevGold grants gold.
func DevGold(state *State, amount int) Events {
	return GainGold(state, amount)
}

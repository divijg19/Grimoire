package adapters

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJSONStoreLock_ExcludesSecondProcess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	first := NewJSONStore(path)
	second := NewJSONStore(path)

	if err := first.Lock(); err != nil {
		t.Fatalf("first lock: %v", err)
	}
	defer func() { _ = first.Unlock() }()

	if err := second.Lock(); !errors.Is(err, ErrSaveLocked) {
		t.Fatalf("expected ErrSaveLocked, got %v", err)
	}

	if err := first.Unlock(); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if err := second.Lock(); err != nil {
		t.Fatalf("second lock after release: %v", err)
	}
	if err := second.Unlock(); err != nil {
		t.Fatalf("second unlock: %v", err)
	}
}

func TestJSONStoreSave_WritesVersionedJSONAndNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "save.json")
	store := NewJSONStore(path)

	state, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := store.Save(state); err != nil {
		t.Fatalf("save: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read save: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("save is not valid JSON: %v", err)
	}
	if _, ok := decoded["version"]; !ok {
		t.Fatalf("save is missing the version field: %s", data)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("leftover temp file: %s", e.Name())
		}
	}
}

func TestJSONStoreLoad_RefusesNewerSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	payload := `{"version": 99, "player": {}, "meta": {}}`
	if err := os.WriteFile(path, []byte(payload), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	store := NewJSONStore(path)
	state, err := store.Load()
	if err == nil {
		t.Fatalf("expected an error for a newer schema")
	}
	if state != nil {
		t.Fatalf("expected nil state so the caller refuses to overwrite")
	}
	if _, statErr := os.Stat(path); statErr != nil {
		t.Fatalf("newer save must not be removed: %v", statErr)
	}
}

func TestJSONStoreLoad_ReadErrorIsFatal(t *testing.T) {
	dir := t.TempDir()
	store := NewJSONStore(dir) // reading a directory fails

	state, err := store.Load()
	if err == nil {
		t.Fatalf("expected a read error")
	}
	if state != nil {
		t.Fatalf("expected nil state for an unreadable save")
	}
}

func TestStateNormalize_RepairsInvalidValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	payload := `{
	  "version": 2,
	  "player": {"hp": -5, "max_hp": 0, "sp": -2, "gold": -1, "level": 0, "xp": -3,
	             "inventory": {"Torch": 1, "bad": 0}},
	  "meta": {"location": "", "command_count": -4, "quests_completed": -2, "quest_progress": -1}
	}`
	if err := os.WriteFile(path, []byte(payload), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	state, err := NewJSONStore(path).Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if state.Player.HP != 0 || state.Player.MaxHP != 100 || state.Player.SP != 0 {
		t.Fatalf("unexpected player repair: hp=%d max=%d sp=%d", state.Player.HP, state.Player.MaxHP, state.Player.SP)
	}
	if state.Player.Gold != 0 || state.Player.XP != 0 || state.Player.Level != 1 {
		t.Fatalf("unexpected numeric repair: gold=%d xp=%d level=%d", state.Player.Gold, state.Player.XP, state.Player.Level)
	}
	if state.Meta.Location != "starting_village" || state.Meta.CommandCount != 0 {
		t.Fatalf("unexpected meta repair: %+v", state.Meta)
	}
	if _, ok := state.Player.Inventory["bad"]; ok {
		t.Fatalf("zero-count inventory entry survived normalization")
	}
	if state.Player.Inventory["torch"] != 1 {
		t.Fatalf("inventory ID was not normalized: %+v", state.Player.Inventory)
	}
}

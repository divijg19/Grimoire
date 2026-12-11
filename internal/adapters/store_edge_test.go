package adapters

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/divijg19/Grimoire/internal/engine"
)

func TestSeededMathRNG_IsDeterministic(t *testing.T) {
	a := NewSeededMathRNG(42)
	b := NewSeededMathRNG(42)

	for i := 0; i < 20; i++ {
		if av, bv := a.Intn(100), b.Intn(100); av != bv {
			t.Fatalf("Intn diverged at %d: %d vs %d", i, av, bv)
		}
	}
	if af, bf := a.Float64(), b.Float64(); af != bf {
		t.Fatalf("Float64 diverged: %v vs %v", af, bf)
	}
}

func TestMathRNG_Ranges(t *testing.T) {
	r := NewMathRNG()
	for i := 0; i < 100; i++ {
		if v := r.Intn(10); v < 0 || v >= 10 {
			t.Fatalf("Intn out of range: %d", v)
		}
		if f := r.Float64(); f < 0 || f >= 1 {
			t.Fatalf("Float64 out of range: %v", f)
		}
	}
}

func TestJSONStoreUnlock_WithoutLockIsSafe(t *testing.T) {
	store := NewJSONStore(filepath.Join(t.TempDir(), "save.json"))
	if err := store.Unlock(); err != nil {
		t.Fatalf("unlock without lock: %v", err)
	}
}

func TestJSONStoreLock_ErrorInMissingDirectory(t *testing.T) {
	store := NewJSONStore(filepath.Join(t.TempDir(), "missing", "save.json"))
	if err := store.Lock(); err == nil {
		t.Fatalf("expected a lock error in a missing directory")
	}
}

func TestJSONStoreSave_ErrorOnUnwritableDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory permissions behave differently on Windows")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	state := engine.DefaultState()
	store := NewJSONStore(filepath.Join(dir, "save.json"))
	if err := store.Save(&state); err == nil {
		t.Skip("directory is still writable (running as root?)")
	}
}

func TestJSONStoreLoad_EmptyObjectUsesDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	if err := os.WriteFile(path, []byte(`{}`), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	state, err := NewJSONStore(path).Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if state.Version != engine.SaveVersion || state.Player.MaxHP != engine.DefaultMaxHP {
		t.Fatalf("empty save was not normalized: %+v", state)
	}
}

func TestJSONStoreLoad_ListInventoryIsNotShimmed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "save.json")
	payload := `{"version":2,"player":{"inventory":["torch"]},"meta":{}}`
	if err := os.WriteFile(path, []byte(payload), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	state, err := NewJSONStore(path).Load()
	if err == nil {
		t.Fatalf("expected a corrupt-save error for a legacy list inventory")
	}
	if state == nil {
		t.Fatalf("expected a default state alongside the warning")
	}

	entries, readErr := os.ReadDir(dir)
	if readErr != nil {
		t.Fatalf("read dir: %v", readErr)
	}
	found := false
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "save.json.corrupt.") {
			found = true
		}
	}
	if !found {
		t.Fatalf("corrupt save was not backed up")
	}
}

func TestJSONStoreLoad_LeavesCorruptSaveWhenBackupNameIsTooLong(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("path-length limits differ on Windows")
	}
	path := filepath.Join(t.TempDir(), strings.Repeat("a", 250))
	const corrupt = "{"
	if err := os.WriteFile(path, []byte(corrupt), 0o600); err != nil {
		t.Skipf("filesystem does not support fixture filename: %v", err)
	}
	if _, err := os.Lstat(path + ".corrupt.20060102_150405"); err == nil || os.IsNotExist(err) {
		t.Skip("filesystem supports the longer backup filename")
	}
	state, err := NewJSONStore(path).Load()
	if state != nil || err == nil || !strings.Contains(err.Error(), "backup failed") {
		t.Fatalf("Load() got state %v, error %v; want a backup error", state, err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != corrupt {
		t.Fatalf("original save changed: %q, %v", got, err)
	}
}

func TestJSONStoreSave_NormalizesBeforeWriting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	store := NewJSONStore(path)

	state := engine.DefaultState()
	state.Player.HP = 500
	state.Meta.Location = "bogus"
	if err := store.Save(&state); err != nil {
		t.Fatalf("save: %v", err)
	}

	reloaded, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if reloaded.Player.HP != reloaded.Player.MaxHP {
		t.Fatalf("HP was not clamped before save: %d/%d", reloaded.Player.HP, reloaded.Player.MaxHP)
	}
	if reloaded.Meta.Location != engine.DefaultLocation {
		t.Fatalf("location was not normalized before save: %q", reloaded.Meta.Location)
	}
}

func TestJSONStoreSave_ReplaceFailureCleansTempFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "save.json")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatalf("mkdir target: %v", err)
	}

	state := engine.DefaultState()
	store := NewJSONStore(target)
	if err := store.Save(&state); err == nil {
		t.Fatalf("expected a replace error when the target is a directory")
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("temp file left behind: %s", e.Name())
		}
	}
}

func TestJSONStoreLock_ErrorWhenLockPathIsDirectory(t *testing.T) {
	dir := t.TempDir()
	save := filepath.Join(dir, "save.json")
	if err := os.Mkdir(save+".lock", 0o755); err != nil {
		t.Fatalf("mkdir lock path: %v", err)
	}

	store := NewJSONStore(save)
	if err := store.Lock(); err == nil {
		t.Fatalf("expected a lock error when the lock path is a directory")
	}
}

func TestJSONStore_EncounterRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	store := NewJSONStore(path)
	state := engine.DefaultState()

	if _, err := engine.BeginEncounter(&state, engine.Enemies["goblin"], NewSeededMathRNG(1), 1); err != nil {
		t.Fatalf("begin encounter: %v", err)
	}
	state.Encounter.EnemyHP = 2

	if err := store.Save(&state); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.Encounter == nil {
		t.Fatalf("encounter was not persisted")
	}
	if loaded.Encounter.EnemyHP != 2 {
		t.Fatalf("encounter HP = %d, want 2", loaded.Encounter.EnemyHP)
	}
}

func TestJSONStoreSave_RefusesNewerSchema(t *testing.T) {
	store := NewJSONStore(filepath.Join(t.TempDir(), "save.json"))
	state := engine.DefaultState()
	state.Version = 99
	if err := store.Save(&state); err == nil {
		t.Fatalf("expected a newer-schema save to be refused")
	}
}

func TestJSONStore_ExpeditionRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	store := NewJSONStore(path)
	state := engine.DefaultState()

	if _, err := engine.Embark(&state, NewSeededMathRNG(5)); err != nil {
		t.Fatalf("embark: %v", err)
	}
	current := state.Expedition.Current
	count := len(state.Expedition.Nodes)

	if err := store.Save(&state); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.Expedition == nil {
		t.Fatalf("expedition was not persisted")
	}
	if loaded.Expedition.Current != current || len(loaded.Expedition.Nodes) != count {
		t.Fatalf("expedition changed across save/load")
	}
}

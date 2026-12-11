package adapters

import (
	"path/filepath"
	"testing"

	"github.com/divijg19/Grimoire/internal/engine"
)

func benchStore(b *testing.B) (*JSONStore, *engine.State) {
	b.Helper()
	store := NewJSONStore(filepath.Join(b.TempDir(), "save.json"))
	state := engine.DefaultState()
	return store, &state
}

func BenchmarkJSONStoreSave(b *testing.B) {
	store, state := benchStore(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := store.Save(state); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkJSONStoreLoad(b *testing.B) {
	store, state := benchStore(b)
	if err := store.Save(state); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := store.Load(); err != nil {
			b.Fatal(err)
		}
	}
}

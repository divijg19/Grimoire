package ports

import "github.com/divijg19/Grimoire/internal/engine"

// Store abstracts game state persistence.
type Store interface {
	// Load returns a previously saved state.
	// If no save exists, it returns engine.DefaultState().
	Load() (*engine.State, error)

	// Save persists the given state atomically.
	Save(state *engine.State) error
}

// Locker is implemented by stores that can hold an exclusive process lock.
// Callers should lock before loading and keep the lock until exit.
type Locker interface {
	Lock() error
	Unlock() error
}

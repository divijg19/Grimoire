package engine

// ================================
// RNG Port (used by combat)
// ================================

// RNG is injected to keep combat deterministic and testable.
type RNG interface {
	Intn(n int) int   // returns [0, n)
	Float64() float64 // returns [0.0, 1.0)
}

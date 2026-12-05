// Package clockstate is the standard way agents publish their latest state
// and the read-only handle pages and rules use to read it.
package clockstate

import "sync"

// Source is a read-only view of the latest published value.
type Source[T any] interface {
	// Snapshot returns the latest value, or false if nothing has been published yet.
	Snapshot() (T, bool)
}

// Store holds the latest value an agent has published. The zero value is ready to use.
type Store[T any] struct {
	mu    sync.RWMutex
	value T
	set   bool
}

// Set publishes v, replacing any previous value.
func (s *Store[T]) Set(v T) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.value = v
	s.set = true
}

// Snapshot returns the latest published value, or false before the first Set.
func (s *Store[T]) Snapshot() (T, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.value, s.set
}

type missing[T any] struct{}

func (missing[T]) Snapshot() (T, bool) {
	var zero T
	return zero, false
}

// Missing returns a Source that never has a value, for agents that are not configured.
func Missing[T any]() Source[T] {
	return missing[T]{}
}

type fixed[T any] struct {
	value T
}

func (f fixed[T]) Snapshot() (T, bool) {
	return f.value, true
}

// Fixed returns a Source that always has v.
func Fixed[T any](v T) Source[T] {
	return fixed[T]{value: v}
}

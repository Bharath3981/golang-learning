// Package generics covers Week 5: type parameters and constraints.
package generics

import "cmp"

// Map applies f to every element and returns the results.
func Map[T, U any](in []T, f func(T) U) []U {
	// TODO
	return nil
}

// Filter returns the elements for which keep returns true.
func Filter[T any](in []T, keep func(T) bool) []T {
	// TODO
	return nil
}

// Reduce folds the slice into a single value, starting from init.
func Reduce[T, A any](in []T, init A, f func(A, T) A) A {
	// TODO
	return init
}

// Max returns the largest element; ok is false for an empty slice.
// cmp.Ordered allows ints, floats and strings.
func Max[T cmp.Ordered](in []T) (max T, ok bool) {
	// TODO
	return
}

// Stack is a generic LIFO stack. Its zero value is ready to use.
type Stack[T any] struct {
	items []T
}

// Push adds v to the top.
func (s *Stack[T]) Push(v T) {
	// TODO
}

// Pop removes and returns the top element; ok is false when empty.
func (s *Stack[T]) Pop() (v T, ok bool) {
	// TODO
	return
}

// Len returns the number of elements.
func (s *Stack[T]) Len() int {
	// TODO
	return 0
}

// Set is a generic set built on a map. comparable is required for map keys.
type Set[T comparable] map[T]struct{}

// NewSet returns a set containing items.
func NewSet[T comparable](items ...T) Set[T] {
	// TODO
	return nil
}

// Has reports whether v is in the set.
func (s Set[T]) Has(v T) bool {
	// TODO
	return false
}

// Intersect returns a new set with elements in both s and other.
func (s Set[T]) Intersect(other Set[T]) Set[T] {
	// TODO
	return nil
}

// Package chezmoiset implements a generic set type.
//
// FIXME use golang.org/x/exp/collection/set when Go 1.28 is released
package chezmoiset

import (
	"iter"
	"maps"
)

// A Set[E] is a set of elements of type E.
//
//nolint:staticcheck
type Set[E comparable] map[E]struct{}

// Collect creates a new set containing the elements of the sequence.
func Collect[E comparable](seq iter.Seq[E]) Set[E] {
	x := make(Set[E])
	for e := range seq {
		x[e] = struct{}{}
	}
	return x
}

// Of creates a new set containing the elements of the sequence.
func Of[E comparable](elems ...E) Set[E] {
	x := make(Set[E], len(elems))
	for _, e := range elems {
		x[e] = struct{}{}
	}
	return x
}

// All returns an iterator over the sequence of elements of x.
func (x Set[E]) All() iter.Seq[E] {
	return maps.Keys(x)
}

// Contains reports whether set x contains element e.
func (x Set[E]) Contains(e E) bool {
	_, ok := x[e]
	return ok
}

// Delete removes e from the set. It reports whether len(x) changed.
func (x Set[E]) Delete(e E) bool {
	n := len(x)
	delete(x, e)
	return len(x) != n
}

// DifferenceWith updates x to the difference of x and y. In other words, it
// removes from x all the elements of y.
func (x Set[E]) DifferenceWith(y Set[E]) {
	for e := range y {
		delete(x, e)
	}
}

// Insert adds e to x.
func (x Set[E]) Insert(e E) bool {
	n := len(x)
	x[e] = struct{}{}
	return len(x) != n
}

// Len returns the number of elements in x.
func (x Set[E]) Len() int {
	return len(x)
}

// UnionWith updates x to the union of x and y.
func (x Set[E]) UnionWith(y Set[E]) {
	maps.Copy(x, y)
}

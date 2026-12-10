// Package bimap holds a map that links the values of one type to the values of another, one to one,
// and can be read from either side. It imports nothing of the project.
package stablebimap

import (
	"iter"
	"maps"
	"slices"
)

// BiMap links each V1 to one V2 and each V2 to one V1. The two sides are the same in every way
// except which type is which.
//
// Every method that takes or gives one side has a twin for the other (GetByV1 and GetByV2,
// UnlinkByV1 and UnlinkByV2, AllV1 and AllV2).
//
// A link is one position in two slices, vals1 and vals2, and each side has an index from its value
// to that position. A link is stored once, so a Clone copies two slices and two small indexes. Link
// and Unlink change both sides at once, and there is no other way to change it, so the sides cannot
// disagree.
//
// The links are visited in the order they were made, except that removing one moves the last link
// into its place (as stablemap.Map does, so a removal costs O(1)). The order is a function of the
// sequence of Link and Unlink calls and of nothing else.
//
// The zero BiMap is empty and ready to use. It is not safe for concurrent use: the goroutine that
// owns it is the only one that touches it. What another goroutine reads is a Clone of it.
type BiMap[V1, V2 comparable] struct {
	index1 map[V1]int
	index2 map[V2]int
	vals1  []V1
	vals2  []V2
}

// Len returns how many links there are.
func (biMap *BiMap[V1, V2]) Len() int { return len(biMap.vals1) }

// Link links v1 to v2. The links are one to one, so a link that either of them already had is
// replaced: v1 leaves the V2 it had, and v2 leaves the V1 it had.
func (biMap *BiMap[V1, V2]) Link(v1 V1, v2 V2) {
	if biMap.index1 == nil {
		biMap.index1, biMap.index2 = map[V1]int{}, map[V2]int{}
	}
	if i, ok := biMap.index2[v2]; ok && biMap.vals1[i] != v1 {
		biMap.removeAt(i) // v2 belonged to another V1: it is taken from it
	}
	if i, ok := biMap.index1[v1]; ok {
		delete(biMap.index2, biMap.vals2[i])
		biMap.vals2[i] = v2
		biMap.index2[v2] = i
		return
	}
	i := len(biMap.vals1)
	biMap.vals1 = append(biMap.vals1, v1)
	biMap.vals2 = append(biMap.vals2, v2)
	biMap.index1[v1], biMap.index2[v2] = i, i
}

// UnlinkByV1 removes the link of v1. It reports whether v1 was linked.
func (biMap *BiMap[V1, V2]) UnlinkByV1(v1 V1) bool {
	i, ok := biMap.index1[v1]
	if !ok {
		return false
	}
	biMap.removeAt(i)
	return true
}

// UnlinkByV2 removes the link of v2. It reports whether v2 was linked.
func (biMap *BiMap[V1, V2]) UnlinkByV2(v2 V2) bool {
	i, ok := biMap.index2[v2]
	if !ok {
		return false
	}
	biMap.removeAt(i)
	return true
}

// GetByV1 returns the V2 that v1 is linked to.
func (biMap *BiMap[V1, V2]) GetByV1(v1 V1) (V2, bool) {
	i, ok := biMap.index1[v1]
	if !ok {
		var zero V2
		return zero, false
	}
	return biMap.vals2[i], true
}

// GetByV2 returns the V1 that v2 is linked to.
func (biMap *BiMap[V1, V2]) GetByV2(v2 V2) (V1, bool) {
	i, ok := biMap.index2[v2]
	if !ok {
		var zero V1
		return zero, false
	}
	return biMap.vals1[i], true
}

// AllV1 visits the links in a fixed order, each as a V1 and the V2 it is linked to.
func (biMap *BiMap[V1, V2]) AllV1() iter.Seq2[V1, V2] {
	return func(yield func(V1, V2) bool) {
		for i := range biMap.vals1 {
			if !yield(biMap.vals1[i], biMap.vals2[i]) {
				return
			}
		}
	}
}

// AllV2 visits the same links in the same order, each as a V2 and the V1 it is linked to.
func (biMap *BiMap[V1, V2]) AllV2() iter.Seq2[V2, V1] {
	return func(yield func(V2, V1) bool) {
		for i := range biMap.vals2 {
			if !yield(biMap.vals2[i], biMap.vals1[i]) {
				return
			}
		}
	}
}

// Clone returns a copy that shares nothing with the map. The values are identifiers, comparable
// values that are never changed in place, so they are copied by assignment.
func (biMap *BiMap[V1, V2]) Clone() BiMap[V1, V2] {
	return BiMap[V1, V2]{
		index1: maps.Clone(biMap.index1), index2: maps.Clone(biMap.index2),
		vals1: slices.Clone(biMap.vals1), vals2: slices.Clone(biMap.vals2),
	}
}

// removeAt removes the link at a position: the last link moves into its place.
func (biMap *BiMap[V1, V2]) removeAt(i int) {
	last := len(biMap.vals1) - 1
	delete(biMap.index1, biMap.vals1[i])
	delete(biMap.index2, biMap.vals2[i])
	if i != last {
		biMap.vals1[i], biMap.vals2[i] = biMap.vals1[last], biMap.vals2[last]
		biMap.index1[biMap.vals1[i]] = i
		biMap.index2[biMap.vals2[i]] = i
	}
	var zero1 V1
	var zero2 V2
	biMap.vals1[last], biMap.vals2[last] = zero1, zero2 // hold nothing that is no longer linked
	biMap.vals1 = biMap.vals1[:last]
	biMap.vals2 = biMap.vals2[:last]
}

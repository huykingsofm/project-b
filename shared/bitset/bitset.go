// Package bitset holds a fixed number of bits. It imports nothing of the project.
package bitset

import (
	"errors"
	"math/bits"
)

// ErrNegativeLength is returned by New for a length below zero.
var ErrNegativeLength = errors.New("bitset: the length cannot be negative")

// ErrWords is returned by FromWords for a number of words that k bits do not take.
var ErrWords = errors.New("bitset: the number of words is not the one the length takes")

// Array is K bits, all clear when it is made, numbered from 0 to K-1. A bit outside that range
// reads as clear and cannot be changed, so a wrong index never panics.
type Array struct {
	words []uint64
	k     int
}

// New makes an Array of k bits.
func New(k int) (*Array, error) {
	if k < 0 {
		return nil, ErrNegativeLength
	}
	return &Array{words: make([]uint64, (k+63)/64), k: k}, nil
}

// FromWords makes an Array of k bits from the words that Words gave, which it keeps as they are:
// the caller does not change them afterwards. It clears the bits past k in the last of them.
func FromWords(k int, words []uint64) (*Array, error) {
	if k < 0 {
		return nil, ErrNegativeLength
	}
	if len(words) != (k+63)/64 {
		return nil, ErrWords
	}
	a := &Array{words: words, k: k}
	if rest := uint(k) & 63; rest != 0 {
		a.words[len(a.words)-1] &= 1<<rest - 1
	}
	return a, nil
}

// Len is the number of bits, K.
func (array *Array) Len() int { return array.k }

// Get reports whether bit i is set; a bit outside the array is not.
func (array *Array) Get(i int) bool {
	if uint(i) >= uint(array.k) {
		return false
	}
	return array.words[i>>6]&(1<<(uint(i)&63)) != 0
}

// Set sets bit i and reports whether i is inside the array.
func (array *Array) Set(i int) bool {
	if uint(i) >= uint(array.k) {
		return false
	}
	array.words[i>>6] |= 1 << (uint(i) & 63)
	return true
}

// Clear clears bit i and reports whether i is inside the array.
func (array *Array) Clear(i int) bool {
	if uint(i) >= uint(array.k) {
		return false
	}
	array.words[i>>6] &^= 1 << (uint(i) & 63)
	return true
}

// Count is the number of bits that are set.
func (array *Array) Count() int {
	n := 0
	for _, w := range array.words {
		n += bits.OnesCount64(w)
	}
	return n
}

// AnyInRange reports whether any of the n bits from bit lo is set. The part of the range outside
// the array is clear, so it is not looked at. It reads one word for each 64 bits of the range, and
// a range inside one word takes a single read.
func (array *Array) AnyInRange(lo, n int) bool {
	if n <= 0 || lo >= array.k {
		return false
	}
	if lo < 0 {
		n += lo
		lo = 0
		if n <= 0 {
			return false
		}
	}
	n = min(n, array.k-lo)
	hi := lo + n - 1
	first, last := lo>>6, hi>>6
	head := ^uint64(0) << (uint(lo) & 63)
	tail := ^uint64(0) >> (63 - uint(hi)&63)
	if first == last {
		return array.words[first]&head&tail != 0
	}
	if array.words[first]&head != 0 || array.words[last]&tail != 0 {
		return true
	}
	for _, w := range array.words[first+1 : last] {
		if w != 0 {
			return true
		}
	}
	return false
}

// Words returns the bits as the words they are kept in, bit 0 the lowest bit of the first word: a
// copy, which the caller may keep. FromWords reads it back.
func (array *Array) Words() []uint64 { return append([]uint64(nil), array.words...) }

// Clone returns a copy that shares nothing with the Array.
func (array *Array) Clone() *Array {
	return &Array{words: append([]uint64(nil), array.words...), k: array.k}
}

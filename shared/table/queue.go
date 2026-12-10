package table

import (
	"cmp"
	"iter"
	"slices"
	"sort"
)

// Prioritier is what an element of a PriorityQueue says of itself: its priority, the smaller the
// sooner. It is read once, when the element is added, and the element must not change its answer
// after that: the queue does not see it.
type Prioritier[P cmp.Ordered] interface{ Priority() P }

// slot is where an element stands in the order of a queue.
type slot[P cmp.Ordered] struct {
	key int64
	p   P
}

// PriorityQueue is a list of elements that are taken one by one, the one with the smallest priority
// first, and the ones of the same priority in the order they came. It remembers every element it
// held in this round until Reset, the ones that were taken and the ones still to be taken, and
// walks them in that order. It has the columns of a Table, which find every element it holds, taken
// or not: what the queue says of an element is only where it stands, and what else is true of it
// (that it was cancelled, for one) is for the element to say.
//
// An element that is added while others are being taken goes after the one taken last: it is
// ordered among the elements still to be taken and never before one that was taken already, so one
// that is smaller than all of them is the next to be taken. The elements are added one by one with
// Add, or all at once with BuildFrom, which orders them once instead of at each Add.
//
// The key of an element is a number that the queue gives it, in the order they were added, from 0
// after each Reset. The zero PriorityQueue is empty and ready to use. It is not safe for concurrent
// use. Do not Add while a Pending or a Lookup is being walked.
type PriorityQueue[V Prioritier[P], P cmp.Ordered] struct {
	vals  []V // by key
	cols  columns[int64, V]
	order []slot[P] // every element, from the first to the last it will be taken
	next  int       // the position in order of the element that is taken next
}

// Len returns how many elements the queue holds, the ones taken included.
func (priorityQueue *PriorityQueue[V, P]) Len() int { return len(priorityQueue.vals) }

// Get returns the element with the key, taken or not.
func (priorityQueue *PriorityQueue[V, P]) Get(key int64) (V, bool) {
	if key < 0 || key >= int64(len(priorityQueue.vals)) {
		var zero V
		return zero, false
	}
	return priorityQueue.vals[key], true
}

// Reset takes every element out and keeps the memory and the columns.
func (priorityQueue *PriorityQueue[V, P]) Reset() {
	clear(priorityQueue.vals)
	priorityQueue.vals = priorityQueue.vals[:0]
	priorityQueue.cols.reset()
	clear(priorityQueue.order)
	priorityQueue.order, priorityQueue.next = priorityQueue.order[:0], 0
}

// Add puts an element in the queue, in its place among the elements still to be taken, and returns
// its key.
func (priorityQueue *PriorityQueue[V, P]) Add(v V) int64 {
	s := priorityQueue.add(v)
	rest := priorityQueue.order[priorityQueue.next:]
	at := priorityQueue.next + sort.Search(len(rest), func(i int) bool { return rest[i].p > s.p })
	priorityQueue.order = slices.Insert(priorityQueue.order, at, s)
	return s.key
}

// BuildFrom makes the queue hold the elements, in the order they are given for the same priority,
// and takes out what it held. It is what Reset and an Add of each element make, with the order done
// once.
func (priorityQueue *PriorityQueue[V, P]) BuildFrom(vs []V) {
	priorityQueue.Reset()
	for _, v := range vs {
		priorityQueue.order = append(priorityQueue.order, priorityQueue.add(v))
	}
	// the keys rise with the position, so a stable sort by priority is the order of (priority, key)
	slices.SortStableFunc(priorityQueue.order,
		func(a, b slot[P]) int { return cmp.Compare(a.p, b.p) })
}

// Next takes the next element, the one with the smallest priority among those not taken, and of
// those the first that came. It returns false when there is none.
func (priorityQueue *PriorityQueue[V, P]) Next() (int64, V, bool) {
	if priorityQueue.next >= len(priorityQueue.order) {
		var zero V
		return 0, zero, false
	}
	key := priorityQueue.order[priorityQueue.next].key
	priorityQueue.next++
	return key, priorityQueue.vals[key], true
}

// All walks every element from the first of the order, the ones that were taken included.
func (priorityQueue *PriorityQueue[V, P]) All() iter.Seq2[int64, V] {
	return func(yield func(int64, V) bool) {
		for _, s := range priorityQueue.order {
			if !yield(s.key, priorityQueue.vals[s.key]) {
				return
			}
		}
	}
}

// Pending walks the elements not taken yet, from the next one, in the order Next gives them.
func (priorityQueue *PriorityQueue[V, P]) Pending() iter.Seq2[int64, V] {
	return func(yield func(int64, V) bool) {
		for i := priorityQueue.next; i < len(priorityQueue.order); i++ {
			key := priorityQueue.order[i].key
			if !yield(key, priorityQueue.vals[key]) {
				return
			}
		}
	}
}

// Index declares a column of one key, as Table.Index does. Lookup finds the elements that were
// taken as well as the others.
func (priorityQueue *PriorityQueue[V, P]) Index[IK comparable](keyOf func(V) (IK, bool)) error {
	return priorityQueue.cols.declare1(keyOf, priorityQueue.All())
}

// Index2 declares a column of two keys, as Table.Index2 does.
func (priorityQueue *PriorityQueue[V, P]) Index2[A,
	B comparable](keyOf func(V) (A, B, bool)) error {
	return priorityQueue.cols.declare2(keyOf, priorityQueue.All())
}

// Lookup walks the elements whose column of the key type IK has the key, taken or not, in the
// stable order of the column (the order they were added in, since the queue never takes one out of
// its columns before Reset).
func (priorityQueue *PriorityQueue[V, P]) Lookup[IK comparable](ik IK) iter.Seq2[int64, V] {
	return func(yield func(int64, V) bool) {
		priorityQueue.each(priorityQueue.cols.keys1(ik), yield)
	}
}

// LookupAs is Lookup that gives each element as a T, and leaves out the ones that are not one.
func (priorityQueue *PriorityQueue[V, P]) LookupAs[IK comparable, T any](ik IK) iter.Seq2[int64,
	T] {
	return as[int64, V, T](priorityQueue.Lookup(ik))
}

// Lookup2 walks the elements whose column of the key types (A, B) has both keys.
func (priorityQueue *PriorityQueue[V, P]) Lookup2[A, B comparable](a A, b B) iter.Seq2[int64, V] {
	return func(yield func(int64, V) bool) {
		priorityQueue.each(priorityQueue.cols.keys2(a, b), yield)
	}
}

// Lookup2As is Lookup2 that gives each element as a T, and leaves out the ones that are not one.
func (priorityQueue *PriorityQueue[V, P]) Lookup2As[A, B comparable, T any](a A,
	b B) iter.Seq2[int64, T] {
	return as[int64, V, T](priorityQueue.Lookup2(a, b))
}

// Lookup2First walks the elements whose column of two keys that starts with the
// key type A has the first key.
func (priorityQueue *PriorityQueue[V, P]) Lookup2First[A comparable](a A) iter.Seq2[int64, V] {
	return func(yield func(int64, V) bool) {
		priorityQueue.each(priorityQueue.cols.keys2First(a), yield)
	}
}

// add stores an element and gives it its key, and does not put it in the order.
func (priorityQueue *PriorityQueue[V, P]) add(v V) slot[P] {
	key := int64(len(priorityQueue.vals))
	priorityQueue.vals = append(priorityQueue.vals, v)
	priorityQueue.cols.add(key, v)
	return slot[P]{key: key, p: v.Priority()}
}

// each gives the elements of the keys. It is a function of its own, not a closure, so that a
// Lookup is small enough to be put where it is walked and makes no allocation.
func (priorityQueue *PriorityQueue[V, P]) each(keys []int64, yield func(int64, V) bool) {
	for _, k := range keys {
		if !yield(k, priorityQueue.vals[k]) {
			return
		}
	}
}

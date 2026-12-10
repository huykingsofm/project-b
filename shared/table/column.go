package table

import (
	"slices"

	"github.com/huykingsofm/project-b/shared/stablemap"
)

// column is what the columns of a table or a queue ask of each column, whatever the type of its
// key.
type column[K comparable, V any] interface {
	add(k K, v V)
	remove(k K, v V)
	// change is remove of the old value and add of the new one, and nothing when the new value has
	// the same keys as the old one: the key stays where it is in its buckets.
	change(k K, old, v V)
	clone() column[K, V]
	reset()
}

// column1 is a column of one key: the keys of the data, by the key of their value.
type column1[K comparable, V any, IK comparable] struct {
	keyOf   func(V) (IK, bool)
	buckets stablemap.Map[IK, bucket[K]]
}

func (column1 *column1[K, V, IK]) add(k K, v V) {
	ik, ok := column1.keyOf(v)
	if !ok {
		return
	}
	if b := column1.buckets.Ptr(ik); b != nil {
		b.add(k)
		return
	}
	column1.buckets.Set(ik, bucket[K]{k})
}

func (column1 *column1[K, V, IK]) remove(k K, v V) {
	ik, ok := column1.keyOf(v)
	if !ok {
		return
	}
	if b := column1.buckets.Ptr(ik); b != nil {
		b.remove(k)
		if len(*b) == 0 {
			column1.buckets.Delete(ik)
		}
	}
}

func (column1 *column1[K, V, IK]) change(k K, old, v V) {
	oldKey, oldOK := column1.keyOf(old)
	newKey, newOK := column1.keyOf(v)
	if oldOK == newOK && (!oldOK || oldKey == newKey) {
		return
	}
	column1.remove(k, old)
	column1.add(k, v)
}

func (column1 *column1[K, V, IK]) reset() { column1.buckets.Clear() }

func (c *column1[K, V, IK]) clone() column[K, V] {
	n := &column1[K, V, IK]{keyOf: c.keyOf}
	for ik, b := range c.buckets.All() {
		n.buckets.Set(ik, slices.Clone(b))
	}
	return n
}

// keys is a view of the keys that have the key. Do not change it, and do not keep it past the next
// change of the column.
func (column1 *column1[K, V, IK]) keys(ik IK) []K {
	b, _ := column1.buckets.Get(ik)
	return b
}

type node[K, B comparable] struct {
	all bucket[K]
	byB stablemap.Map[B, bucket[K]]
}

// bucket is the keys that have one key of a column, in a stable order: the order they were added
// in, except that removing one moves the last into its place, so the order is a function of the
// calls and nothing else. Removing costs the size of the bucket (it looks for the key).
type bucket[K comparable] []K

func (bucket *bucket[K]) add(k K) { *bucket = append(*bucket, k) }

func (bucket *bucket[K]) remove(k K) {
	i := slices.Index(*bucket, k)
	if i < 0 {
		return
	}
	last := len(*bucket) - 1
	(*bucket)[i] = (*bucket)[last]
	var zero K
	(*bucket)[last] = zero
	*bucket = (*bucket)[:last]
}

// column2 is a column of two keys: for the first key, all the keys of the data, and for each
// second key, those that have it.
type column2[K comparable, V any, A, B comparable] struct {
	keyOf func(V) (A, B, bool)
	byA   stablemap.Map[A, *node[K, B]]
}

func (column2 *column2[K, V, A, B]) add(k K, v V) {
	a, b, ok := column2.keyOf(v)
	if !ok {
		return
	}
	n, ok := column2.byA.Get(a)
	if !ok {
		n = &node[K, B]{}
		column2.byA.Set(a, n)
	}
	n.all.add(k)
	if s := n.byB.Ptr(b); s != nil {
		s.add(k)
		return
	}
	n.byB.Set(b, bucket[K]{k})
}

func (column2 *column2[K, V, A, B]) remove(k K, v V) {
	a, b, ok := column2.keyOf(v)
	if !ok {
		return
	}
	n, ok := column2.byA.Get(a)
	if !ok {
		return
	}
	n.all.remove(k)
	if s := n.byB.Ptr(b); s != nil {
		s.remove(k)
		if len(*s) == 0 {
			n.byB.Delete(b)
		}
	}
	if len(n.all) == 0 {
		column2.byA.Delete(a)
	}
}

func (column2 *column2[K, V, A, B]) change(k K, old, v V) {
	oldA, oldB, oldOK := column2.keyOf(old)
	newA, newB, newOK := column2.keyOf(v)
	if oldOK == newOK && (!oldOK || (oldA == newA && oldB == newB)) {
		return
	}
	column2.remove(k, old)
	column2.add(k, v)
}

func (column2 *column2[K, V, A, B]) reset() { column2.byA.Clear() }

func (c *column2[K, V, A, B]) clone() column[K, V] {
	out := &column2[K, V, A, B]{keyOf: c.keyOf}
	for a, n := range c.byA.All() {
		cn := &node[K, B]{all: slices.Clone(n.all)}
		for b, s := range n.byB.All() {
			cn.byB.Set(b, slices.Clone(s))
		}
		out.byA.Set(a, cn)
	}
	return out
}

func (column2 *column2[K, V, A, B]) keysOfFirst(a A) []K {
	n, ok := column2.byA.Get(a)
	if !ok {
		return nil
	}
	return n.all
}

func (column2 *column2[K, V, A, B]) keysOf(a A, b B) []K {
	n, ok := column2.byA.Get(a)
	if !ok {
		return nil
	}
	s, _ := n.byB.Get(b)
	return s
}

package config

import "sync/atomic"

// Current is what a Store holds at one moment: the snapshot of the last document it took, which
// holds the text of every variable that the document set, and how many documents the store has
// taken.
type Current struct {
	Snapshot *Snapshot
	// Generation is how many documents were applied; 0 when none was.
	Generation uint64
}

// Store holds the configuration of the world outside the game: the document that a file, a service
// or a person gave, which a cluster brings into its coordinator engine (see engine.Cluster). It
// is not what the engines read: they read the state of the coordinator engine, through their
// stable view, which the event log records. It is safe for any goroutine.
type Store struct {
	cur     atomic.Pointer[Current]
	changed chan struct{}
}

// NewStore returns a store that holds the document: the text of the value of every variable. It
// returns an error, and no store, when the document is not a whole configuration.
func NewStore(document map[string]string) (*Store, error) {
	snapshot, err := Build(document)
	if err != nil {
		return nil, err
	}
	s := &Store{changed: make(chan struct{}, 1)}
	s.cur.Store(&Current{Snapshot: snapshot})
	return s, nil
}

// Apply takes the document as the whole configuration: it must give every variable. When a value
// is wrong, a variable is missing, or a fixed variable would change, it returns the error and
// changes nothing. One goroutine calls Apply at a time.
func (store *Store) Apply(document map[string]string) error {
	snap, err := Build(document)
	if err != nil {
		return err
	}
	if err := snap.checkFixed(store.cur.Load().Snapshot); err != nil {
		return err
	}
	store.cur.Store(&Current{Snapshot: snap, Generation: store.cur.Load().Generation + 1})
	select {
	case store.changed <- struct{}{}:
	default: // one signal is waiting already, and it reads the latest
	}
	return nil
}

// Current returns what the store holds now. A nil store holds nothing: its snapshot is nil.
func (store *Store) Current() Current {
	if store == nil {
		return Current{}
	}
	return *store.cur.Load()
}

// Snapshot returns the configuration that the store holds now.
func (store *Store) Snapshot() ReadOnlySnapshot { return store.Current().Snapshot }

// Changed is signalled after an Apply: a receiver that wakes reads Current, which is at least as
// new as the signal. A nil store never signals.
func (store *Store) Changed() <-chan struct{} {
	if store == nil {
		return nil
	}
	return store.changed
}

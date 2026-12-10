// Package authmemory keeps the accounts of the auth service in memory, for the tests: they are gone
// when the process stops.
package authmemory

import (
	"sync"

	"github.com/huykingsofm/project-b/server/service/auth"
)

var _ auth.Store = (*Store)(nil)

// Store is the accounts, safe for any goroutine to use.
type Store struct {
	mu         sync.Mutex
	last       auth.PlayerID
	kinds      map[auth.PlayerID]auth.AccountKind
	guests     map[auth.TokenHash]auth.PlayerID
	characters map[auth.PlayerID]auth.CharacterID
}

// New makes a store with no account.
func New() *Store {
	return &Store{
		kinds:      map[auth.PlayerID]auth.AccountKind{},
		guests:     map[auth.TokenHash]auth.PlayerID{},
		characters: map[auth.PlayerID]auth.CharacterID{},
	}
}

// NewTemporaryAccount makes a temporary account; the IDs are 1, 2, 3, and so on, for every kind.
func (store *Store) NewTemporaryAccount(string) (auth.PlayerID, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.newAccount(auth.AccountKindTemporary), nil
}

// DeleteTemporaryAccount deletes the temporary account and its link.
func (store *Store) DeleteTemporaryAccount(player auth.PlayerID) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if store.kinds[player] == auth.AccountKindTemporary {
		delete(store.kinds, player)
		delete(store.characters, player)
	}
	return nil
}

// DeleteTemporaryAccounts deletes every temporary account and its link.
func (store *Store) DeleteTemporaryAccounts() error {
	store.mu.Lock()
	defer store.mu.Unlock()
	for player, kind := range store.kinds {
		if kind == auth.AccountKindTemporary {
			delete(store.kinds, player)
			delete(store.characters, player)
		}
	}
	return nil
}

// FindOrMakeGuestAccount returns the guest account of the hash, made when there is none.
func (store *Store) FindOrMakeGuestAccount(hash auth.TokenHash) (auth.PlayerID, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if player, ok := store.guests[hash]; ok {
		return player, nil
	}
	player := store.newAccount(auth.AccountKindGuest)
	store.guests[hash] = player
	return player, nil
}

// LinkCharacter says that the player, which has an account, plays the character, unless it has a
// link already.
func (store *Store) LinkCharacter(player auth.PlayerID, character auth.CharacterID) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, ok := store.kinds[player]; !ok {
		return nil
	}
	if _, linked := store.characters[player]; !linked {
		store.characters[player] = character
	}
	return nil
}

// UnlinkCharacter deletes the link of the player to its character.
func (store *Store) UnlinkCharacter(player auth.PlayerID) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	delete(store.characters, player)
	return nil
}

// CharacterOf returns the character that the player plays.
func (store *Store) CharacterOf(player auth.PlayerID) (auth.CharacterID, bool, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	character, ok := store.characters[player]
	return character, ok, nil
}

// KindOf returns the kind of the account of the player.
func (store *Store) KindOf(player auth.PlayerID) (auth.AccountKind, bool, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	kind, ok := store.kinds[player]
	return kind, ok, nil
}

// newAccount counts the next ID and keeps its kind; the caller holds the lock.
func (store *Store) newAccount(kind auth.AccountKind) auth.PlayerID {
	store.last++
	store.kinds[store.last] = kind
	return store.last
}

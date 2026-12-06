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
func (s *Store) NewTemporaryAccount(string) (auth.PlayerID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.newAccount(auth.AccountKindTemporary), nil
}

// DeleteTemporaryAccount deletes the temporary account and its link.
func (s *Store) DeleteTemporaryAccount(player auth.PlayerID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.kinds[player] == auth.AccountKindTemporary {
		delete(s.kinds, player)
		delete(s.characters, player)
	}
	return nil
}

// DeleteTemporaryAccounts deletes every temporary account and its link.
func (s *Store) DeleteTemporaryAccounts() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for player, kind := range s.kinds {
		if kind == auth.AccountKindTemporary {
			delete(s.kinds, player)
			delete(s.characters, player)
		}
	}
	return nil
}

// FindOrMakeGuestAccount returns the guest account of the hash, made when there is none.
func (s *Store) FindOrMakeGuestAccount(hash auth.TokenHash) (auth.PlayerID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if player, ok := s.guests[hash]; ok {
		return player, nil
	}
	player := s.newAccount(auth.AccountKindGuest)
	s.guests[hash] = player
	return player, nil
}

// LinkCharacter says that the player, which has an account, plays the character, unless it has a
// link already.
func (s *Store) LinkCharacter(player auth.PlayerID, character auth.CharacterID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.kinds[player]; !ok {
		return nil
	}
	if _, linked := s.characters[player]; !linked {
		s.characters[player] = character
	}
	return nil
}

// UnlinkCharacter deletes the link of the player to its character.
func (s *Store) UnlinkCharacter(player auth.PlayerID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.characters, player)
	return nil
}

// CharacterOf returns the character that the player plays.
func (s *Store) CharacterOf(player auth.PlayerID) (auth.CharacterID, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	character, ok := s.characters[player]
	return character, ok, nil
}

// KindOf returns the kind of the account of the player.
func (s *Store) KindOf(player auth.PlayerID) (auth.AccountKind, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kind, ok := s.kinds[player]
	return kind, ok, nil
}

// newAccount counts the next ID and keeps its kind; the caller holds the lock.
func (s *Store) newAccount(kind auth.AccountKind) auth.PlayerID {
	s.last++
	s.kinds[s.last] = kind
	return s.last
}

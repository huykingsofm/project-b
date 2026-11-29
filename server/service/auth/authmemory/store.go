// Package authmemory keeps the players and the tokens of the auth service in memory: they are gone
// when the server stops.
package authmemory

import (
	"fmt"
	"sync"

	"github.com/huykingsofm/project-b/server/service/auth"
)

var _ auth.Store = (*Store)(nil)

// Store is the players and the tokens, safe for any goroutine to use.
type Store struct {
	mu      sync.Mutex
	last    auth.PlayerID
	names   map[auth.PlayerID]string
	players map[string]auth.PlayerID
}

// New makes a store with no player.
func New() *Store {
	return &Store{names: map[auth.PlayerID]string{}, players: map[string]auth.PlayerID{}}
}

// NewPlayer makes a player with the name; the IDs are 1, 2, 3, and so on.
func (s *Store) NewPlayer(name string) (auth.PlayerID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.last++
	s.names[s.last] = name
	return s.last, nil
}

// SaveToken says that the token belongs to the player, which must exist.
func (s *Store) SaveToken(token string, player auth.PlayerID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.names[player]; !ok {
		return fmt.Errorf("authmemory: there is no player %d", player)
	}
	s.players[token] = player
	return nil
}

// PlayerOfToken returns the player that the token belongs to.
func (s *Store) PlayerOfToken(token string) (auth.PlayerID, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	player, ok := s.players[token]
	return player, ok
}

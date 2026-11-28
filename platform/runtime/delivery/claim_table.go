package delivery

import (
	"errors"
	"fmt"
	"sync"
)

// ErrClaimHeld is returned when a claim is held by another connection.
var ErrClaimHeld = errors.New("delivery: the claim is held by another connection")

// ErrClaimKindHeld is returned when a connection already holds a claim of the same kind.
var ErrClaimKindHeld = errors.New("delivery: the connection already holds a claim of that kind")

// ClaimTable says which connection holds which claim. A claim has one connection, and a connection
// has one claim of each kind. It is safe for any goroutine to use.
type ClaimTable struct {
	mu      sync.Mutex
	holders map[ClaimKey]ConnectionID
	held    map[ConnectionID][]ClaimKey
}

// NewClaimTable makes an empty table.
func NewClaimTable() *ClaimTable {
	return &ClaimTable{holders: map[ClaimKey]ConnectionID{}, held: map[ConnectionID][]ClaimKey{}}
}

// Attach gives the claims to the connection, all or none. It returns an error that wraps
// ErrClaimHeld when another connection holds one of them, and one that wraps ErrClaimKindHeld when
// the connection holds, or is given twice, a claim of the same kind.
func (t *ClaimTable) Attach(connection ConnectionID, claims []ClaimKey) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	kinds := map[uint16]bool{}
	for _, claim := range t.held[connection] {
		kinds[claim.Kind] = true
	}
	for _, claim := range claims {
		if holder, ok := t.holders[claim]; ok && holder != connection {
			return fmt.Errorf(
				"claim %v is held by the connection %d: %w", claim, holder, ErrClaimHeld,
			)
		}
		if kinds[claim.Kind] {
			return fmt.Errorf(
				"the connection %d holds a claim of the kind %d: %w",
				connection, claim.Kind, ErrClaimKindHeld,
			)
		}
		kinds[claim.Kind] = true
	}
	for _, claim := range claims {
		t.holders[claim] = connection
		t.held[connection] = append(t.held[connection], claim)
	}
	return nil
}

// Release takes every claim from the connection and returns them, in the order they were given.
func (t *ClaimTable) Release(connection ConnectionID) []ClaimKey {
	t.mu.Lock()
	defer t.mu.Unlock()
	claims := t.held[connection]
	for _, claim := range claims {
		delete(t.holders, claim)
	}
	delete(t.held, connection)
	return claims
}

// Holder returns the connection that holds the claim.
func (t *ClaimTable) Holder(claim ClaimKey) (ConnectionID, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	connection, ok := t.holders[claim]
	return connection, ok
}

// ClaimsOf returns a copy of the claims that the connection holds, in the order they were given.
func (t *ClaimTable) ClaimsOf(connection ConnectionID) []ClaimKey {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]ClaimKey(nil), t.held[connection]...)
}

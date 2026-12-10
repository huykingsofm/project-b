package delivery

import (
	"errors"
	"fmt"
	"slices"
	"sync"
)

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

// Take gives the claims to the connection, all or none, and takes each from the connection that
// holds it, if there is one. It returns the connections that lost a claim, in the order of their
// IDs. It returns an error that wraps ErrClaimKindHeld, and changes nothing, when the connection
// holds, or is given twice, a claim of the same kind.
func (claimTable *ClaimTable) Take(connection ConnectionID, claims []ClaimKey) ([]ConnectionID,
	error) {
	claimTable.mu.Lock()
	defer claimTable.mu.Unlock()
	kinds := map[uint16]bool{}
	for _, claim := range claimTable.held[connection] {
		kinds[claim.Kind] = true
	}
	for _, claim := range claims {
		if kinds[claim.Kind] {
			return nil, fmt.Errorf(
				"the connection %d holds a claim of the kind %d: %w",
				connection, claim.Kind, ErrClaimKindHeld,
			)
		}
		kinds[claim.Kind] = true
	}
	var losers []ConnectionID
	for _, claim := range claims {
		if holder, ok := claimTable.holders[claim]; ok {
			claimTable.held[holder] = slices.DeleteFunc(claimTable.held[holder],
				func(held ClaimKey) bool {
					return held == claim
				})
			if !slices.Contains(losers, holder) {
				losers = append(losers, holder)
			}
		}
		claimTable.holders[claim] = connection
		claimTable.held[connection] = append(claimTable.held[connection], claim)
	}
	slices.Sort(losers)
	return losers, nil
}

// Release takes every claim from the connection and returns them, in the order they were given.
func (claimTable *ClaimTable) Release(connection ConnectionID) []ClaimKey {
	claimTable.mu.Lock()
	defer claimTable.mu.Unlock()
	claims := claimTable.held[connection]
	for _, claim := range claims {
		delete(claimTable.holders, claim)
	}
	delete(claimTable.held, connection)
	return claims
}

// Holder returns the connection that holds the claim.
func (claimTable *ClaimTable) Holder(claim ClaimKey) (ConnectionID, bool) {
	claimTable.mu.Lock()
	defer claimTable.mu.Unlock()
	connection, ok := claimTable.holders[claim]
	return connection, ok
}

// ClaimsOf returns a copy of the claims that the connection holds, in the order they were given.
func (claimTable *ClaimTable) ClaimsOf(connection ConnectionID) []ClaimKey {
	claimTable.mu.Lock()
	defer claimTable.mu.Unlock()
	return append([]ClaimKey(nil), claimTable.held[connection]...)
}

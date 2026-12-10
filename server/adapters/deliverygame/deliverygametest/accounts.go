package deliverygametest

import (
	"sync"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

var _ deliverygame.Accounts = (*Accounts)(nil)

// Accounts are the accounts of a test, in memory: a player has the kind it was given, and none
// otherwise, so its character is removed when no connection holds it.
type Accounts struct {
	mu     sync.Mutex
	kinds  map[state.PlayerID]deliverygame.AccountKind
	linked map[state.PlayerID]state.CharacterID
}

// NewAccounts makes accounts where no player has one.
func NewAccounts() *Accounts {
	return &Accounts{
		kinds:  map[state.PlayerID]deliverygame.AccountKind{},
		linked: map[state.PlayerID]state.CharacterID{},
	}
}

// SetKind gives the player an account of the kind.
func (accounts *Accounts) SetKind(player state.PlayerID, kind deliverygame.AccountKind) {
	accounts.mu.Lock()
	defer accounts.mu.Unlock()
	accounts.kinds[player] = kind
}

// KindOf returns the kind of the account of the player: AccountKindNone when it has none.
func (accounts *Accounts) KindOf(player state.PlayerID) (deliverygame.AccountKind, error) {
	accounts.mu.Lock()
	defer accounts.mu.Unlock()
	return accounts.kinds[player], nil
}

// LinkCharacter keeps that the player plays the character; the first link stays.
func (accounts *Accounts) LinkCharacter(player state.PlayerID, character state.CharacterID) error {
	accounts.mu.Lock()
	defer accounts.mu.Unlock()
	if _, linked := accounts.linked[player]; !linked {
		accounts.linked[player] = character
	}
	return nil
}

// CharacterOf returns the character that the player was linked to.
func (accounts *Accounts) CharacterOf(player state.PlayerID) (state.CharacterID, bool) {
	accounts.mu.Lock()
	defer accounts.mu.Unlock()
	character, linked := accounts.linked[player]
	return character, linked
}

var _ deliverygame.ClaimHolders = NoClaimHolders{}

// NoClaimHolders says that no connection holds any claim, as at the start of the server.
type NoClaimHolders struct{}

// Holder says that no connection holds the claim.
func (NoClaimHolders) Holder(delivery.ClaimKey) (delivery.ConnectionID, bool) { return 0, false }

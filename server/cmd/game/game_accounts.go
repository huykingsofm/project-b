package main

import (
	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/service/auth"
)

var _ deliverygame.Accounts = gameAccounts{}

// deliveryKindOfAccountKind is the kind of account of the game of the delivery for each kind of the
// service of the accounts.
var deliveryKindOfAccountKind = map[auth.AccountKind]deliverygame.AccountKind{
	auth.AccountKindTemporary: deliverygame.AccountKindTemporary,
	auth.AccountKindGuest:     deliverygame.AccountKindGuest,
}

// gameAccounts is the service of the accounts as the game of the delivery asks for it.
type gameAccounts struct {
	service *auth.Service
}

// KindOf returns the kind of the account of the player: AccountKindNone when it has none.
func (gameAccounts gameAccounts) KindOf(player state.PlayerID) (deliverygame.AccountKind, error) {
	kind, ok, err := gameAccounts.service.KindOf(auth.PlayerID(player))
	if err != nil || !ok {
		return deliverygame.AccountKindNone, err
	}
	return deliveryKindOfAccountKind[kind], nil
}

// LinkCharacter keeps that the player plays the character.
func (gameAccounts gameAccounts) LinkCharacter(player state.PlayerID,
	character state.CharacterID) error {
	return gameAccounts.service.LinkCharacter(auth.PlayerID(player), auth.CharacterID(character))
}

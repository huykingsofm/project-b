package deliverygame

import (
	"sync"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	hiddenevent "github.com/huykingsofm/project-b/server/game/sim/state/hidden/event"
	worldevent "github.com/huykingsofm/project-b/server/game/sim/state/world/event"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/shared/logging"
)

// The kinds of the account of a player, as the game of the delivery needs them.
const (
	// AccountKindNone is a player that has no account: it was deleted, or never made.
	AccountKindNone AccountKind = iota
	// AccountKindTemporary is an account that is not kept: its character goes with it.
	AccountKindTemporary
	// AccountKindGuest is an account that is kept: its character is hidden, never removed.
	AccountKindGuest
)

// The operations on a character whose player no connection holds.
const (
	releaseRemove releaseOperation = iota + 1 // out of the world for good
	releaseHide                               // to the hidden engine, until its player is back
)

// releaseOperationByKind says, for each kind of account, what is done to the character of a
// player that no connection holds (R0). A new kind of account is a new entry.
var releaseOperationByKind = map[AccountKind]releaseOperation{
	AccountKindNone:      releaseRemove,
	AccountKindTemporary: releaseRemove,
	AccountKindGuest:     releaseHide,
}

// sendOfReleaseOperation says, for each operation, the command that asks a zonelayer for it, for a
// character that stands in one.
var sendOfReleaseOperation = map[releaseOperation]func(
	sender CharacterCommandSender, zoneLayer sim.StateID, ids []state.CharacterID,
) bool{
	releaseRemove: CharacterCommandSender.SendRemoval,
	releaseHide: func(
		sender CharacterCommandSender, zoneLayer sim.StateID, ids []state.CharacterID,
	) bool {
		for _, id := range ids {
			if !sender.SendHide(zoneLayer, id) {
				return false
			}
		}
		return true
	},
}

// sendToHiddenOfReleaseOperation says, for each operation, the command that asks the hidden engine
// for it, for a character that is hidden: one that is to be hidden is already.
var sendToHiddenOfReleaseOperation = map[releaseOperation]func(
	sender CharacterCommandSender, characterID state.CharacterID,
) bool{
	releaseRemove: CharacterCommandSender.SendHiddenRemoval,
	releaseHide:   func(CharacterCommandSender, state.CharacterID) bool { return true },
}

// AccountKind is what the account of a player is.
type AccountKind uint8

// Accounts is what the game of the delivery asks of the accounts: the kind of the account of a
// player, and to keep that the player plays a character. The one that starts the server joins it
// to the service of the accounts.
type Accounts interface {
	KindOf(player state.PlayerID) (AccountKind, error)
	LinkCharacter(player state.PlayerID, character state.CharacterID) error
}

// CharacterCommandSender is how the game of the delivery moves the characters that no connection
// holds: it gives an engine a command, without waiting, and says false when the engine did not
// take it (it is not there, or its queue of commands is full). SendRemoval takes characters of a
// zonelayer out of the world, SendHide takes one to the hidden engine, SendShow brings one back
// from it, and SendHiddenRemoval takes one that is hidden out of the world.
type CharacterCommandSender interface {
	SendRemoval(zoneLayer sim.StateID, characterIDs []state.CharacterID) bool
	SendHide(zoneLayer sim.StateID, characterID state.CharacterID) bool
	SendShow(characterID state.CharacterID) bool
	SendHiddenRemoval(characterID state.CharacterID) bool
}

// ClaimHolders says which connection holds a claim; the hub does.
type ClaimHolders interface {
	Holder(claim delivery.ClaimKey) (delivery.ConnectionID, bool)
}

// ReleasedCharacterSender looks after the character of a player that no connection holds: when
// the connection that held the player is gone, and when the server starts. By the kind of its
// account (releaseOperationByKind), it removes the character or hides it, in its zonelayer or in
// the hidden engine; a character is shown by its player (JoinWorld), not here. The hub calls it on
// its goroutine, and the one that starts the server calls SettlePlayedCharacters.
//
// Some cases have no engine to ask when the connection is gone. A character may be on its way from
// one engine to another, and none holds it then; and a player may be gone before the world has
// said which character it plays (PlayerCharacterCreated). So the operation on a character stays in
// pending until it is seen done (the character left the world, or is hidden), and the engine that
// it enters meanwhile is asked again. A character whose hiding was pending, and that is hidden
// while a connection holds its player again, is shown at once: the JoinWorld of that player found
// it still in its zonelayer, and the hidden engine had nothing to show.
type ReleasedCharacterSender struct {
	directory *CharacterDirectory
	sender    CharacterCommandSender
	accounts  Accounts

	mu      sync.Mutex
	holders ClaimHolders
	pending map[state.CharacterID]releaseOperation
}

// NewReleasedCharacterSender makes a sender that finds a character in the directory, the kind of
// the account of its player in the accounts, and gives the commands to the sender.
func NewReleasedCharacterSender(
	directory *CharacterDirectory, sender CharacterCommandSender, accounts Accounts,
) *ReleasedCharacterSender {
	return &ReleasedCharacterSender{
		directory: directory, sender: sender, accounts: accounts,
		pending: map[state.CharacterID]releaseOperation{},
	}
}

// SetClaimHolders gives the sender the hub, which it asks whether a connection holds a player. The
// hub is made with the game, so the sender is given it after, before anything runs. Without it
// every player counts as held.
func (r *ReleasedCharacterSender) SetClaimHolders(holders ClaimHolders) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.holders = holders
}

// ReleaseCharactersOfClaims removes or hides the characters that the players of the claims play.
// A character that is in a zonelayer is asked of that zonelayer at once.
func (r *ReleasedCharacterSender) ReleaseCharactersOfClaims(claims []delivery.ClaimKey) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, claim := range claims {
		if claim.Kind != state.PlayerClaimKind {
			continue
		}
		player := state.PlayerID(claim.ID)
		if characterID, ok := r.directory.CharacterOfPlayer(player); ok {
			r.release(player, characterID)
		}
	}
}

// ApplyEvent follows what the engines say of the characters whose players no connection holds. A
// new character is linked to its player in the accounts; when no connection holds the player, its
// connection went before the character was made, and the character is released at once. An
// operation that is pending is asked of the engine that the character enters, and is forgotten
// when the character left the world or is hidden.
func (r *ReleasedCharacterSender) ApplyEvent(from sim.StateID, event sim.Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch e := event.(type) {
	case worldevent.PlayerCharacterCreated:
		if err := r.accounts.LinkCharacter(e.PlayerID, e.CharacterID); err != nil {
			logging.Error("deliverygame: the character of a player was not linked",
				"player", e.PlayerID, "character", e.CharacterID, "err", err)
		}
		if !r.held(e.PlayerID) {
			r.release(e.PlayerID, e.CharacterID)
		}
	case worldevent.PlayerLeft:
		delete(r.pending, e.CharacterID)
	case zonelayerevent.CharacterEntered:
		if operation, isPending := r.pending[e.CharacterID]; isPending {
			r.send(operation, from, []state.CharacterID{e.CharacterID})
		}
	case zonelayerevent.CharacterLeft:
		if e.LeftTheWorld {
			delete(r.pending, e.CharacterID)
		}
	case hiddenevent.CharacterHidden:
		operation, isPending := r.pending[e.CharacterID]
		switch {
		case !isPending:
		case operation == releaseHide:
			delete(r.pending, e.CharacterID)
			if r.held(e.PlayerID) {
				r.show(e.CharacterID)
			}
		default:
			r.sendToHidden(operation, e.CharacterID)
		}
	case hiddenevent.CharacterRemoved:
		delete(r.pending, e.CharacterID)
	}
}

// SettlePlayedCharacters removes or hides, by the kind of the account of its player, every
// character that a person plays in a zonelayer, and removes the hidden ones that are not kept,
// which is what the server does when it starts: no connection holds any of them then. It is given
// what CharacterDirectory.LoadFromCopies returns.
func (r *ReleasedCharacterSender) SettlePlayedCharacters(
	playedCharacterIDsByZoneLayer map[sim.StateID][]state.CharacterID,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for zoneLayer, ids := range playedCharacterIDsByZoneLayer {
		byOperation := map[releaseOperation][]state.CharacterID{}
		for _, id := range ids {
			player, _ := r.directory.PlayerOfCharacter(id)
			operation := r.operationOf(player)
			r.pending[id] = operation
			byOperation[operation] = append(byOperation[operation], id)
		}
		for operation, ofOperation := range byOperation {
			r.send(operation, zoneLayer, ofOperation)
		}
	}
	for _, id := range r.directory.HiddenCharacterIDs() {
		player, _ := r.directory.PlayerOfCharacter(id)
		r.release(player, id)
	}
}

// releaseOperation is what is done to a character whose player no connection holds.
type releaseOperation uint8

// release makes the operation on the character pending, by the kind of the account of its player,
// and asks the engine that holds it: the hidden engine, or its zonelayer. A character that is to
// be hidden and is hidden already needs nothing. The caller holds the lock.
func (r *ReleasedCharacterSender) release(player state.PlayerID, characterID state.CharacterID) {
	operation := r.operationOf(player)
	if r.directory.IsHidden(characterID) {
		if operation != releaseHide {
			r.pending[characterID] = operation
			r.sendToHidden(operation, characterID)
		}
		return
	}
	r.pending[characterID] = operation
	zoneLayer, ok := r.directory.TagsOfCharacter(characterID).IDOfKind(state.ZoneLayerTagKind)
	if ok {
		r.send(operation, sim.StateID(zoneLayer), []state.CharacterID{characterID})
	}
}

// operationOf is what is done to the character of the player, by the kind of its account. An
// account that cannot be read is taken for a guest: a character that is kept is never lost.
func (r *ReleasedCharacterSender) operationOf(player state.PlayerID) releaseOperation {
	kind, err := r.accounts.KindOf(player)
	if err != nil {
		logging.Error("deliverygame: the kind of an account was not read, it is kept",
			"player", player, "err", err)
		kind = AccountKindGuest
	}
	return releaseOperationByKind[kind]
}

// held reports whether a connection holds the player. The caller holds the lock.
func (r *ReleasedCharacterSender) held(player state.PlayerID) bool {
	if r.holders == nil {
		return true
	}
	_, held := r.holders.Holder(PlayerClaimKey(player))
	return held
}

// show asks the hidden engine for the character. The caller holds the lock.
func (r *ReleasedCharacterSender) show(characterID state.CharacterID) {
	if !r.sender.SendShow(characterID) {
		logging.Warn("deliverygame: the hidden engine did not take the show of a character",
			"character", characterID)
	}
}

func (r *ReleasedCharacterSender) sendToHidden(
	operation releaseOperation, characterID state.CharacterID,
) {
	if !sendToHiddenOfReleaseOperation[operation](r.sender, characterID) {
		logging.Warn("deliverygame: the hidden engine did not take a command for a character",
			"character", characterID, "operation", operation)
	}
}

func (r *ReleasedCharacterSender) send(
	operation releaseOperation, zoneLayer sim.StateID, ids []state.CharacterID,
) {
	if !sendOfReleaseOperation[operation](r.sender, zoneLayer, ids) {
		logging.Warn("deliverygame: a zonelayer did not take a command for characters",
			"zonelayer", zoneLayer, "characters", ids, "operation", operation)
	}
}

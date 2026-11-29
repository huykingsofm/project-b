package deliverygame

import (
	"sync"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldevent "github.com/huykingsofm/project-b/server/game/sim/state/world/event"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/shared/logging"
)

// CharacterRemovalSender is how the game of the delivery takes characters out of the world: it
// gives a zonelayer the command to do it, without waiting, and says false when the zonelayer did
// not take it (it is not there, or its queue of commands is full).
type CharacterRemovalSender interface {
	SendRemoval(zoneLayer sim.StateID, characterIDs []state.CharacterID) bool
}

// ClaimHolders says which connection holds a claim; the hub does.
type ClaimHolders interface {
	Holder(claim delivery.ClaimKey) (delivery.ConnectionID, bool)
}

// GuestCharacterRemover takes the character that a person plays out of the world when the
// connection that held the person is gone, and when the server starts: until the characters of a
// person can be hidden, a character that no connection holds must not stand in a zonelayer. The
// hub calls it on its goroutine, and the one that starts the server calls RemovePlayedCharacters.
//
// Two cases have no zonelayer to ask when the connection is gone. A character may be on its way
// from one zonelayer to another, and no zonelayer holds it then; and a player may be gone before
// the world has said which character it plays (PlayerJoined). So a character that is asked for
// stays in pendingRemovals until it is seen to leave the world, and a zonelayer that it enters
// meanwhile is asked again.
type GuestCharacterRemover struct {
	directory     *CharacterDirectory
	removalSender CharacterRemovalSender

	mu              sync.Mutex
	holders         ClaimHolders
	pendingRemovals map[state.CharacterID]struct{}
}

// NewGuestCharacterRemover makes a remover that finds a character in the directory and gives the
// commands to the removal sender.
func NewGuestCharacterRemover(
	directory *CharacterDirectory, removalSender CharacterRemovalSender,
) *GuestCharacterRemover {
	return &GuestCharacterRemover{
		directory: directory, removalSender: removalSender,
		pendingRemovals: map[state.CharacterID]struct{}{},
	}
}

// SetClaimHolders gives the remover the hub, which it asks whether a connection still holds a
// player when the world says that the player has a character. The hub is made with the game, so
// the remover is given it after, before anything runs. Without it every player counts as held.
func (r *GuestCharacterRemover) SetClaimHolders(holders ClaimHolders) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.holders = holders
}

// RemoveCharactersOfReleasedClaims asks for the removal of the characters that the players of the
// claims play. A character that is in a zonelayer is asked of that zonelayer at once.
func (r *GuestCharacterRemover) RemoveCharactersOfReleasedClaims(claims []delivery.ClaimKey) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, claim := range claims {
		if claim.Kind != state.PlayerClaimKind {
			continue
		}
		if characterID, ok := r.directory.CharacterOfPlayer(state.PlayerID(claim.ID)); ok {
			r.remove(characterID)
		}
	}
}

// ApplyEventToPendingRemovals sends the removal of a character whose removal is pending as soon as
// it enters a zonelayer (until then no zonelayer holds it), and forgets one that left the world. A
// player that the world says has a character, and that no connection holds, is one whose
// connection went before the character was made: the character is removed at once.
func (r *GuestCharacterRemover) ApplyEventToPendingRemovals(from sim.StateID, event sim.Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch e := event.(type) {
	case worldevent.PlayerJoined:
		if r.holders == nil {
			return
		}
		if _, held := r.holders.Holder(PlayerClaimKey(e.PlayerID)); !held {
			r.remove(e.CharacterID)
		}
	case worldevent.PlayerLeft:
		delete(r.pendingRemovals, e.CharacterID)
	case zonelayerevent.CharacterEntered:
		if _, isPendingRemoval := r.pendingRemovals[e.CharacterID]; isPendingRemoval {
			r.send(from, []state.CharacterID{e.CharacterID})
		}
	case zonelayerevent.CharacterLeft:
		if e.LeftTheWorld {
			delete(r.pendingRemovals, e.CharacterID)
		}
	}
}

// RemovePlayedCharacters asks every zonelayer for the removal of the characters that a person plays
// in it, which is what the server does when it starts: no connection holds any of them then. It is
// given what CharacterDirectory.LoadFromCopies returns, and gives one command to each zonelayer.
func (r *GuestCharacterRemover) RemovePlayedCharacters(
	playedCharacterIDsByZoneLayer map[sim.StateID][]state.CharacterID,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for zoneLayer, ids := range playedCharacterIDsByZoneLayer {
		for _, id := range ids {
			r.pendingRemovals[id] = struct{}{}
		}
		r.send(zoneLayer, ids)
	}
}

// remove makes the removal of the character pending, and asks the zonelayer that holds it. The
// caller holds the lock.
func (r *GuestCharacterRemover) remove(characterID state.CharacterID) {
	r.pendingRemovals[characterID] = struct{}{}
	zoneLayer, ok := r.directory.TagsOfCharacter(characterID).IDOfKind(state.ZoneLayerTagKind)
	if ok {
		r.send(sim.StateID(zoneLayer), []state.CharacterID{characterID})
	}
}

func (r *GuestCharacterRemover) send(zoneLayer sim.StateID, ids []state.CharacterID) {
	if !r.removalSender.SendRemoval(zoneLayer, ids) {
		logging.Warn("deliverygame: a zonelayer did not take the removal of characters",
			"zonelayer", zoneLayer, "characters", ids)
	}
}

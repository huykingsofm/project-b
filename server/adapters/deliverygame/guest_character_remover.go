package deliverygame

import (
	"sync"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/shared/logging"
)

// CharacterRemovalSender is how the game of the delivery takes characters out of the world: it
// gives a zonelayer the command to do it, without waiting, and says false when the zonelayer did
// not take it (it is not there, or its queue of commands is full).
type CharacterRemovalSender interface {
	SendRemoval(zoneLayer sim.StateID, characterIDs []state.CharacterID) bool
}

// GuestCharacterRemover takes the characters that a person plays out of the world when the
// connection that held them is gone, and when the server starts: until the characters of a person
// can be hidden, a character that no connection holds must not stand in a zonelayer. The hub calls
// it on its goroutine, and the one that starts the server calls RemovePlayed.
//
// A character may be on its way from one zonelayer to another when its connection is released, and
// no zonelayer holds it then. So a character that is asked for stays in pending until it is seen
// to leave the world, and a zonelayer that it enters meanwhile is asked again.
type GuestCharacterRemover struct {
	directory *CharacterDirectory
	sender    CharacterRemovalSender

	mu      sync.Mutex
	pending map[state.CharacterID]struct{}
}

// NewGuestCharacterRemover makes a remover that finds a character in the directory and gives the
// commands to the sender.
func NewGuestCharacterRemover(
	directory *CharacterDirectory, sender CharacterRemovalSender,
) *GuestCharacterRemover {
	return &GuestCharacterRemover{
		directory: directory, sender: sender, pending: map[state.CharacterID]struct{}{},
	}
}

// ClaimsReleased asks for the removal of the characters that a person played through the
// connection: the character claims of a connection that also held a player claim. A character
// that is in a zonelayer is asked of that zonelayer at once.
func (r *GuestCharacterRemover) ClaimsReleased(claims []delivery.ClaimKey) {
	if !holdsAPlayer(claims) {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, claim := range claims {
		if claim.Kind != characterClaimKind {
			continue
		}
		id := state.CharacterID(claim.ID)
		r.pending[id] = struct{}{}
		if zoneLayer, ok := r.directory.TagsOfCharacter(id).IDOfKind(state.ZoneLayerTagKind); ok {
			r.send(sim.StateID(zoneLayer), []state.CharacterID{id})
		}
	}
}

// ApplyEvent asks again for a character that was asked for and has entered a zonelayer since, and
// forgets one that has left the world.
func (r *GuestCharacterRemover) ApplyEvent(from sim.StateID, event sim.Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch e := event.(type) {
	case zonelayerevent.CharacterEntered:
		if _, asked := r.pending[e.CharacterID]; asked {
			r.send(from, []state.CharacterID{e.CharacterID})
		}
	case zonelayerevent.CharacterLeft:
		if e.LeftTheWorld {
			delete(r.pending, e.CharacterID)
		}
	}
}

// RemovePlayed asks every zonelayer for the removal of the characters that a person plays in it,
// which is what the server does when it starts: no connection holds any of them then. It is given
// what CharacterDirectory.LoadFromCopies returns, and gives one command to each zonelayer.
func (r *GuestCharacterRemover) RemovePlayed(played map[sim.StateID][]state.CharacterID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for zoneLayer, ids := range played {
		for _, id := range ids {
			r.pending[id] = struct{}{}
		}
		r.send(zoneLayer, ids)
	}
}

func (r *GuestCharacterRemover) send(zoneLayer sim.StateID, ids []state.CharacterID) {
	if !r.sender.SendRemoval(zoneLayer, ids) {
		logging.Warn("deliverygame: a zonelayer did not take the removal of characters",
			"zonelayer", zoneLayer, "characters", ids)
	}
}

func holdsAPlayer(claims []delivery.ClaimKey) bool {
	for _, claim := range claims {
		if claim.Kind == playerClaimKind {
			return true
		}
	}
	return false
}

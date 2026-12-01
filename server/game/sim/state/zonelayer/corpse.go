package zonelayer

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/entity"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

// AddCorpseEntity lays the corpse of a kind on the ground at a position, to be removed at the tick
// expiry, and returns its entity.
func (s *State) AddCorpseEntity(kind state.KindID, at state.Vec, expiry uint64) state.EntityID {
	s.lastEntityID++
	id := state.EntityID(s.lastEntityID)
	e := entity.NewCorpseEntity(id, at, kind, expiry)
	s.entities.Set(id, e)
	s.addToGrid(e)
	s.events.Add(event.CorpseAppeared{
		EntityID: id, Kind: kind, Pos: at, Visibility: state.VisibilityOf(e),
	})
	return id
}

// RemoveCorpseEntity takes a corpse off the ground. It reports whether the entity was one.
func (s *State) RemoveCorpseEntity(entityID state.EntityID) bool {
	e, ok := s.entities.Get(entityID)
	if !ok {
		return false
	}
	corpse, isCorpse := e.(entity.CorpseEntity)
	if !isCorpse {
		return false
	}
	s.entities.Delete(entityID)
	s.dropFromGrid(corpse)
	s.events.Add(event.CorpseDisappeared{
		EntityID: entityID, At: corpse.Position(), Visibility: state.VisibilityOf(corpse),
	})
	return true
}

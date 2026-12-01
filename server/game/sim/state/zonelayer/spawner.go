package zonelayer

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// Spawner is where monsters of a species appear in a zonelayer: how many of them live, and how many
// are on their way, since the world makes them and sends them (WorldCharacterCreateAction). The
// world makes the spawner from the configuration and sends it to the zonelayer, with the group that
// its monsters are in. A value (R13).
type Spawner struct {
	id       state.SpawnerID
	spec     state.SpawnerSpec
	template state.CharacterTemplate
	group    state.Group
	// alive is how many monsters of the spawner are in the zonelayer, and pending how many were
	// asked of the world and have not come: since when, in ticks of the zonelayer, so that what was
	// lost on the way is let go of
	alive, pending int32
	pendingSince   uint64
}

// ID is the number of the spawner in its zonelayer.
func (s Spawner) ID() state.SpawnerID { return s.id }

// Spec is where, how many and how often.
func (s Spawner) Spec() state.SpawnerSpec { return s.spec }

// Template is what each monster of the spawner is made from.
func (s Spawner) Template() state.CharacterTemplate { return s.template }

// Group is the group that the monsters of the spawner are in.
func (s Spawner) Group() state.Group { return s.group }

// Alive is how many monsters of the spawner are in the zonelayer.
func (s Spawner) Alive() int32 { return s.alive }

// Pending is how many monsters were asked of the world and have not come.
func (s Spawner) Pending() int32 { return s.pending }

// Missing is how many monsters the spawner lacks: the most it has, less the ones that live and the
// ones that are on their way.
func (s Spawner) Missing() int32 { return max(0, s.spec.Max-s.alive-s.pending) }

func decodeSpawner(r *binary.Reader, version codec.Version) (Spawner, error) {
	s := Spawner{id: r.Uint[state.SpawnerID]()}
	var err error
	if s.spec, err = state.DecodeSpawnerSpec(r, version); err != nil {
		return Spawner{}, err
	}
	if s.template, err = state.DecodeCharacterTemplate(r, version); err != nil {
		return Spawner{}, err
	}
	if s.group, err = state.DecodeGroup(r); err != nil {
		return Spawner{}, err
	}
	s.alive, s.pending, s.pendingSince = r.Int[int32](), r.Int[int32](), r.Uvarint()
	return s, r.Err()
}

func (s Spawner) encode(w *binary.Writer) {
	w.Uvarint(uint64(s.id))
	s.spec.Encode(w)
	s.template.Encode(w)
	s.group.Encode(w)
	w.Varint(int64(s.alive))
	w.Varint(int64(s.pending))
	w.Uvarint(s.pendingSince)
}

// AddSpawner makes a spawner of the spec, with the template of its monsters and their group, and
// returns its number.
func (s *State) AddSpawner(
	spec state.SpawnerSpec, template state.CharacterTemplate, group state.Group,
) state.SpawnerID {
	s.lastSpawnerID++
	s.spawners.Set(s.lastSpawnerID, Spawner{
		id: s.lastSpawnerID, spec: spec, template: template, group: group,
	})
	return s.lastSpawnerID
}

// SpawnerByID returns the spawner with the number.
func (s *State) SpawnerByID(id state.SpawnerID) (Spawner, bool) { return s.spawners.Get(id) }

// NoteMonstersAsked records that `count` monsters of the spawner were asked of the world at the
// tick. A request that has not been answered by `timeout` ticks after the last one is let go of
// first, since a message that was lost never answers.
func (s *State) NoteMonstersAsked(id state.SpawnerID, count int32, tick, timeout uint64) {
	sp := s.spawners.Ptr(id)
	if sp == nil {
		return
	}
	if sp.pending > 0 && tick-sp.pendingSince > timeout {
		sp.pending = 0
	}
	sp.pending += count
	sp.pendingSince = tick
}

// NoteMonsterNotMade records that a monster that was asked of the world was not made (it had no
// place to stand on).
func (s *State) NoteMonsterNotMade(id state.SpawnerID) {
	if sp := s.spawners.Ptr(id); sp != nil {
		sp.pending = max(0, sp.pending-1)
	}
}

// ForgetStaleRequests lets go of the monsters that were asked of the world more than `timeout`
// ticks ago and have not come.
func (s *State) ForgetStaleRequests(id state.SpawnerID, tick, timeout uint64) {
	if sp := s.spawners.Ptr(id); sp != nil && sp.pending > 0 && tick-sp.pendingSince > timeout {
		sp.pending = 0
	}
}

// monsterArrived counts a monster of the spawner that is in the zonelayer.
func (s *State) monsterArrived(id state.SpawnerID) {
	if sp := s.spawners.Ptr(id); sp != nil {
		sp.alive++
		sp.pending = max(0, sp.pending-1)
	}
}

// monsterGone counts a monster of the spawner that is not in the zonelayer any more.
func (s *State) monsterGone(id state.SpawnerID) {
	if sp := s.spawners.Ptr(id); sp != nil {
		sp.alive = max(0, sp.alive-1)
	}
}

// ReplaceMonsterWithCorpse takes the monster whose body is the entity out of the zonelayer, which
// tells the clients that it left, and lays its corpse where it died, when its species leaves one
// for a while: the corpse is removed at the tick that it returns. It reports whether the entity is
// the body of a monster.
func (s *State) ReplaceMonsterWithCorpse(
	bodyID state.EntityID, tick uint64,
) (corpseID state.EntityID, removeAt uint64, laid bool, ok bool) {
	characterID, isBody := s.bodies.GetByV2(bodyID)
	if !isBody {
		return 0, 0, false, false
	}
	c, found := s.CharacterByID(characterID)
	body, hasBody := s.entities.Get(bodyID)
	if !found || !hasBody || !c.species.IsMonster() {
		return 0, 0, false, false
	}
	at := body.Position()
	s.removeCharacterEntity(characterID, true)
	kind, leaves := state.CorpseKindOf(c.species)
	if !leaves || c.corpseTicks == 0 {
		return 0, 0, false, true
	}
	removeAt = tick + uint64(c.corpseTicks)
	return s.AddCorpseEntity(kind, at, removeAt), removeAt, true, true
}

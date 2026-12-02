package zonelayer

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// Spawner is where monsters of a species appear in a zonelayer: how many of them live, and how many
// are on their way, since the world makes them and sends them (WorldCharacterCreateAction). The
// zone makes the spawner entity and sends it to each of its zonelayers; the counts are the
// zonelayer's own (R12). A value (R13).
type Spawner struct {
	entity entity.SpawnerEntity
	// alive is how many monsters of the spawner are in the zonelayer, and pending how many were
	// asked of the world and have not come: since when, in ticks of the zonelayer, so that what was
	// lost on the way is let go of
	alive, pending int32
	pendingSince   uint64
}

// ID is the ID of the spawner in its zone.
func (s Spawner) ID() state.EntityID { return s.entity.ID() }

// Spec is where, how many and how often.
func (s Spawner) Spec() state.SpawnerSpec { return s.entity.Spec() }

// Template is what each monster of the spawner is made from.
func (s Spawner) Template() state.CharacterTemplate { return s.entity.Template() }

// Group is the group that the monsters of the spawner are in.
func (s Spawner) Group() state.Group { return s.entity.Group() }

// Alive is how many monsters of the spawner are in the zonelayer.
func (s Spawner) Alive() int32 { return s.alive }

// Pending is how many monsters were asked of the world and have not come.
func (s Spawner) Pending() int32 { return s.pending }

// Missing is how many monsters the spawner lacks: the most it has, less the ones that live and the
// ones that are on their way.
func (s Spawner) Missing() int32 { return max(0, s.entity.Spec().MaxAlive-s.alive-s.pending) }

// Clone returns a spawner that shares nothing with this one: its template holds a list of skills.
func (s Spawner) Clone() Spawner {
	s.entity = s.entity.Clone()
	return s
}

func decodeSpawner(
	r *binary.Reader, version codec.Version, skillDecoder state.SkillDecoder,
) (Spawner, error) {
	made, err := entity.DecodeSpawnerEntity(r, version, skillDecoder)
	if err != nil {
		return Spawner{}, err
	}
	s := Spawner{entity: made}
	s.alive, s.pending, s.pendingSince = r.Int[int32](), r.Int[int32](), r.Uvarint()
	return s, r.Err()
}

func (s Spawner) encode(w *binary.Writer) {
	s.entity.Encode(w)
	w.Varint(int64(s.alive))
	w.Varint(int64(s.pending))
	w.Uvarint(s.pendingSince)
}

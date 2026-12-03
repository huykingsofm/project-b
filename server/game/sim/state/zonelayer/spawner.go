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
func (spawner Spawner) ID() state.EntityID { return spawner.entity.ID() }

// Spec is where, how many and how often.
func (spawner Spawner) Spec() state.SpawnerSpec { return spawner.entity.Spec() }

// Template is what each monster of the spawner is made from.
func (spawner Spawner) Template() state.CharacterTemplate { return spawner.entity.Template() }

// Group is the group that the monsters of the spawner are in.
func (spawner Spawner) Group() state.Group { return spawner.entity.Group() }

// Alive is how many monsters of the spawner are in the zonelayer.
func (spawner Spawner) Alive() int32 { return spawner.alive }

// Pending is how many monsters were asked of the world and have not come.
func (spawner Spawner) Pending() int32 { return spawner.pending }

// Missing is how many monsters the spawner lacks: the most it has, less the ones that live and the
// ones that are on their way.
func (spawner Spawner) Missing() int32 {
	return max(0, spawner.entity.Spec().MaxAlive-spawner.alive-spawner.pending)
}

// Clone returns a spawner that shares nothing with this one: its template holds a list of skills.
func (spawner Spawner) Clone() Spawner {
	spawner.entity = spawner.entity.Clone()
	return spawner
}

func decodeSpawner(
	reader *binary.Reader, version codec.Version, skillDecoder state.SkillDecoder,
) (Spawner, error) {
	made, err := entity.DecodeSpawnerEntity(reader, version, skillDecoder)
	if err != nil {
		return Spawner{}, err
	}
	spawner := Spawner{entity: made}
	spawner.alive, spawner.pending, spawner.pendingSince = reader.Int[int32](), reader.Int[int32](),
		reader.Uvarint()
	return spawner, reader.Err()
}

func (spawner Spawner) encode(writer *binary.Writer) {
	spawner.entity.Encode(writer)
	writer.Varint(int64(spawner.alive))
	writer.Varint(int64(spawner.pending))
	writer.Uvarint(spawner.pendingSince)
}

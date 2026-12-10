package entity

import (
	"errors"
	"fmt"
	"slices"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ErrNoCodec is returned for an entity that cannot be written: it is nil, or its kind has no
// decoder, so what is written could not be read back.
var ErrNoCodec = errors.New("entity: no codec for it")

// ErrUnknownKind is returned when bytes name a number that is not a kind of entity.
var ErrUnknownKind = errors.New("entity: the number is not one of a kind of entity")

// ErrKindNotHeld is returned when bytes name a kind of entity that the state that reads them does
// not hold.
var ErrKindNotHeld = errors.New("entity: the state does not hold this kind of entity")

// decoders is the table of the functions that read an entity of any state, by its kind, each
// next to the Encode that it reads. A test fails when a kind of the register has none.
var decoders = map[state.KindID]func(
	r *binary.Reader, version codec.Version, details state.SkillEntityDetailDecoder,
) (state.Entity, error){
	state.CharacterKindID:   decodeCharacterEntity,
	state.ItemKindID:        decodeItemEntity,
	state.StaticKindID:      decodeStaticEntity,
	state.ExitKindID:        decodeExitEntity,
	state.SpawnerKindID:     decodeSpawnerEntity,
	state.SkillEntityKindID: decodeSkillEntity,
	// the corpse of each species that leaves one
	state.RabbitCorpseKindID: decodeCorpseEntity(state.RabbitCorpseKindID),
	state.DeerCorpseKindID:   decodeCorpseEntity(state.DeerCorpseKindID),
}

// Encode writes an entity: its kind and then what it is made of. It writes nothing, and
// returns ErrNoCodec, for a nil entity or one whose kind has no decoder.
func Encode(writer *binary.Writer, entity state.Entity) error {
	if entity == nil {
		return fmt.Errorf("%w: nil", ErrNoCodec)
	}
	if _, ok := decoders[entity.KindID()]; !ok {
		return fmt.Errorf("%w: %T has the kind %d", ErrNoCodec, entity, entity.KindID())
	}
	writer.Uvarint(uint64(entity.KindID()))
	entity.Encode(writer)
	return nil
}

// Decode reads what Encode wrote, of the data version given, with the decoder for the details of
// the things of the skills (a state that holds none gives nil). Each state holds the kinds that it
// chooses, and a kind outside held is refused with ErrKindNotHeld, so a state never reads an
// entity that it could not have written.
func Decode(
	reader *binary.Reader, version codec.Version, held []state.KindID,
	details state.SkillEntityDetailDecoder,
) (state.Entity, error) {
	code := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	decode, ok := decoders[state.KindID(code)]
	if !ok || code > 0xffff {
		return nil, fmt.Errorf("%w: %d", ErrUnknownKind, code)
	}
	if !slices.Contains(held, state.KindID(code)) {
		return nil, fmt.Errorf("%w: %d", ErrKindNotHeld, code)
	}
	return decode(reader, version, details)
}

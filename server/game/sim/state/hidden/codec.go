package hidden

import (
	"fmt"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// DecodeState reads what State.Encode wrote, of the data version given, with the decoder for the
// skills of the characters.
func DecodeState(
	reader *binary.Reader, version codec.Version, skillDecoder state.SkillDecoder,
) (*State, error) {
	hiddenState := NewState(reader.Uint[sim.StateID]())
	hiddenState.tick = reader.Uvarint()
	hiddenState.tickMs = uint32(reader.Uvarint())
	hiddenState.clock = state.DecodeClock(reader, version)
	count := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	// a character takes more than one byte, so a count above what is left is not a count
	if count > uint64(reader.Left()) {
		return nil, fmt.Errorf("%w: %d hidden characters", binary.ErrShort, count)
	}
	for range count {
		hiddenCharacter, err := DecodeHiddenCharacter(reader, version, skillDecoder)
		if err != nil {
			return nil, err
		}
		id := hiddenCharacter.Character.CharacterID()
		if hiddenState.characters.Has(id) {
			return nil, fmt.Errorf("the character %d is hidden twice", id)
		}
		hiddenState.characters.Set(id, hiddenCharacter)
	}
	return hiddenState, reader.Err()
}

// DecodeHiddenCharacter reads what HiddenCharacter.Encode wrote.
func DecodeHiddenCharacter(
	reader *binary.Reader, version codec.Version, skillDecoder state.SkillDecoder,
) (HiddenCharacter, error) {
	character, err := zonelayer.DecodeCharacter(reader, version, skillDecoder)
	if err != nil {
		return HiddenCharacter{}, err
	}
	hiddenCharacter := HiddenCharacter{
		Character: character,
		From: From{
			ZoneLayerID: reader.Uint[sim.StateID](), Position: state.DecodeVec(reader, version),
		},
		HiddenAtUnixMilliseconds: reader.Uvarint(),
	}
	return hiddenCharacter, reader.Err()
}

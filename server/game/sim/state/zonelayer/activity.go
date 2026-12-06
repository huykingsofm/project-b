package zonelayer

import (
	"fmt"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// RunningActivity is an activity that a character does now, with the number that it was given
// when it started (Character.lastActivityNumber) and the tick it started, from which its clients
// are told how long it has run.
type RunningActivity struct {
	Number    uint64
	StartTick uint64
	Activity  state.Activity
}

// Clone returns a copy that shares nothing with the running activity.
func (running RunningActivity) Clone() RunningActivity {
	running.Activity = running.Activity.Clone()
	return running
}

// CharacterActivities are the activities that a character does now, in the order they started.
type CharacterActivities []RunningActivity

// decodeCharacterActivities reads what CharacterActivities.encode wrote, with the decoder for the
// kinds of activity.
func decodeCharacterActivities(
	reader *binary.Reader, version codec.Version, decoder state.ActivityDecoder,
) (CharacterActivities, error) {
	length, err := count(reader)
	if err != nil {
		return nil, err
	}
	activities := make(CharacterActivities, 0, length)
	for range length {
		number, startTick := reader.Uvarint(), reader.Uvarint()
		kind := reader.Uint[state.ActivityKindID]()
		if err := reader.Err(); err != nil {
			return nil, err
		}
		activity, err := decoder.DecodeActivity(kind, reader, version)
		if err != nil {
			return nil, fmt.Errorf("zonelayer: the activity %d: %w", number, err)
		}
		activities = append(activities, RunningActivity{
			Number: number, StartTick: startTick, Activity: activity,
		})
	}
	return activities, reader.Err()
}

// Clone returns a copy that shares nothing with the activities.
func (activities CharacterActivities) Clone() CharacterActivities {
	copied := make(CharacterActivities, len(activities))
	for index, running := range activities {
		copied[index] = running.Clone()
	}
	return copied
}

// encode writes the activities: how many, then the number, the tick it started, the kind and the
// fields of each.
func (activities CharacterActivities) encode(writer *binary.Writer) {
	writer.Uvarint(uint64(len(activities)))
	for _, running := range activities {
		writer.Uvarint(running.Number)
		writer.Uvarint(running.StartTick)
		writer.Uvarint(uint64(running.Activity.Kind()))
		running.Activity.Encode(writer)
	}
}

// hash works the activities into a hash.
func (activities CharacterActivities) hash(hasher *sim.Hasher) {
	for _, running := range activities {
		hasher.U64(running.Number)
		hasher.U64(running.StartTick)
		hasher.U64(uint64(running.Activity.Kind()))
		running.Activity.Hash(hasher)
	}
}

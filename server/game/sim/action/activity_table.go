package action

import (
	"fmt"
	"maps"
	"slices"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// activityKindsByID is every kind of activity, by its number: its name, the tags that it declares
// by hand, how it is read back, and what it settles when something breaks it. A new kind is a new
// entry (R0), with a number of its own (activity_kind_id.go) and its type in a file of its own.
var activityKindsByID = map[state.ActivityKindID]activityKind{
	WalkActivityKindID: {
		name: "walk",
		tags: activityTagsOf(
			ActivityTagMove, ActivityTagBrokenByMove, ActivityTagBrokenBySkill,
		),
		decode: decodeWalkActivity,
	},
	DragonFlightChargeActivityKindID: {
		name: dragonFlightSkillName,
		tags: activityTagsOf(
			ActivityTagSkill, ActivityTagDragonFlight, ActivityTagBusy,
		),
		decode:           decodeDragonFlightChargeActivity,
		whenBroken:       settleBrokenDragonFlightCharge,
		moveSpeedPercent: dragonFlightChargeMoveSpeedPercent.Get,
	},
	SeclusionActivityKindID: {
		name: "seclusion",
		tags: activityTagsOf(
			ActivityTagSeclusion, ActivityTagBrokenByMove, ActivityTagBrokenBySkill,
			ActivityTagBrokenByOtherAction,
		),
		decode: decodeSeclusionActivity,
	},
}

// ActivityKindViews are the kinds of activity, by the order of their numbers.
func ActivityKindViews() []ActivityKindView {
	views := make([]ActivityKindView, 0, len(activityKindsByID))
	for _, id := range slices.Sorted(maps.Keys(activityKindsByID)) {
		kind := activityKindsByID[id]
		views = append(views, ActivityKindView{
			ID: id, Name: kind.name, Tags: kind.tags.Names(),
			SettlesWhenBroken: kind.whenBroken != nil,
		})
	}
	return views
}

// ActivityKindView is what a review of the content is shown of a kind of activity.
type ActivityKindView struct {
	ID   state.ActivityKindID
	Name string
	Tags []string
	// SettlesWhenBroken says that the kind settles something when it is broken (a cooldown)
	SettlesWhenBroken bool
}

// ActivityDecoder reads the activities of this game: it is what a decode of the state of a
// zonelayer is given (state.ActivityDecoder).
type ActivityDecoder struct{}

// DecodeActivity reads the fields of the activity of the kind. It returns an error for a kind that
// is none, and for bytes that are cut.
func (ActivityDecoder) DecodeActivity(
	kind state.ActivityKindID, reader *binary.Reader, version codec.Version,
) (state.Activity, error) {
	known, found := activityKindsByID[kind]
	if !found {
		return nil, fmt.Errorf("action: %d is not the number of a kind of activity", kind)
	}
	return known.decode(reader, version)
}

// activityKind is what the game knows of a kind of activity.
type activityKind struct {
	name   string
	tags   ActivityTags
	decode func(*binary.Reader, codec.Version) (state.Activity, error)
	// moveSpeedPercent is how much of its speed a character keeps while it walks in the activity
	// (100: all of it); nil for all of it
	moveSpeedPercent func(config.ReadOnlySnapshot) int32
	// whenBroken settles what the activity leaves when something else ends it (a charge that a
	// walk breaks keeps a part of its cooldown, a channel takes its band away); nil for nothing
	whenBroken func(
		context *sim.Context, configuration config.ReadOnlySnapshot,
		zoneLayerState *zonelayerstate.State, characterID state.CharacterID,
		activity state.Activity,
	)
}

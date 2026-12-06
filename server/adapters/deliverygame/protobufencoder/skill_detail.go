package protobufencoder

import (
	gamev1 "github.com/huykingsofm/project-b/proto/game/v1"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// What a client is told of each skill: the message of the skill in the oneof of its entity. It
// holds what the server decides (the point after it is held in the range, the numbers fixed at
// the start), never what a client works out by a formula. A skill that tells something new is a
// new entry (R0).
var (
	skillEntityDetailBySkill = map[state.SkillID]func(
		detail state.SkillEntityDetail, into *gamev1.SkillEntityDetail,
	){
		action.DragonFlightSkillID: func(
			detail state.SkillEntityDetail, into *gamev1.SkillEntityDetail,
		) {
			dragons, _ := detail.(action.DragonFlightEntityDetail)
			into.Detail = &gamev1.SkillEntityDetail_DragonFlight{
				DragonFlight: &gamev1.DragonFlightEntity{
					Origin: vecOf(dragons.Origin), Toward: vecOf(dragons.Toward),
					StartUnits: dragons.StartUnits, RangeUnits: dragons.RangeUnits,
					DistanceUnits: dragons.DistanceUnits(), SpeedPerSecond: dragons.SpeedPerSecond,
					RadiusUnits: dragons.RadiusUnits,
				},
			}
		},
	}
)

// activityOf is an activity of a character in the protocol.
func activityOf(view state.ActivityView) *gamev1.Activity {
	return &gamev1.Activity{
		Number: view.Number, Kind: uint32(view.Activity.Kind()),
		MillisecondsLeft: view.MillisecondsLeft, MillisecondsRun: view.MillisecondsRun,
	}
}

func activitiesOf(views []state.ActivityView) []*gamev1.Activity {
	out := make([]*gamev1.Activity, len(views))
	for i, view := range views {
		out[i] = activityOf(view)
	}
	return out
}

// skillEntityOf is what a client is told of a thing of a skill, with what its skill tells.
func skillEntityOf(view state.EntityView) *gamev1.SkillEntityDetail {
	detail := &gamev1.SkillEntityDetail{
		SkillId: uint32(view.SkillID), CasterEntityId: uint64(view.CasterEntityID),
		MillisecondsSinceStart: view.SkillEntityMilliseconds,
	}
	if detailOf, tells := skillEntityDetailBySkill[view.SkillID]; tells {
		detailOf(view.SkillEntityDetail, detail)
	}
	return detail
}

// skillDetailsOf is the skills that a character owns, as the client is told them.
func skillDetailsOf(skills state.Skills) []*gamev1.SkillDetail {
	details := make([]*gamev1.SkillDetail, 0, len(skills))
	for _, owned := range skills {
		details = append(details, skillDetailOf(owned))
	}
	return details
}

// skillDetailOf is a skill as the client is told it: its kind alone, nil for no skill. The client
// works out the rest from the numbers of the configuration.
func skillDetailOf(owned state.Skill) *gamev1.SkillDetail {
	if owned.ID == 0 {
		return nil
	}
	return &gamev1.SkillDetail{SkillId: uint32(owned.ID)}
}

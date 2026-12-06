package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// theDragonsAt is dragons that flew from the origin (0, 0) toward the east, to the distance given
// from it, with a body of 208 units and a radius of 42.
func theDragonsAt(distance int32) action.DragonFlightEntityDetail {
	return action.DragonFlightEntityDetail{
		Toward: state.Vec{X: 1000}, StartUnits: 42, RangeUnits: 665, RadiusUnits: 42,
		SpeedPerSecond: 406, UnitsPerTick: 20, TravelledUnits: distance - 42, BodyUnits: 208,
	}
}

func TestTheFootprintOfTheDragonsCoversTheirBodyBehindWhereTheyAre(t *testing.T) {
	detail := theDragonsAt(500)

	footprint := detail.Footprint(detail.Position())

	if len(footprint) != 5 {
		t.Fatalf("the footprint is %v, want the head and four squares back to the end of the body",
			footprint)
	}
	if footprint[0].Max.X != 542 || footprint[len(footprint)-1].Min.X != 292-42 {
		t.Fatalf("the footprint is from %v to %v, want the end of the body (292) to the head (500)",
			footprint[len(footprint)-1], footprint[0])
	}
}

func TestTheFootprintOfTheDragonsDoesNotGoBackBeyondTheOrigin(t *testing.T) {
	detail := theDragonsAt(100)

	footprint := detail.Footprint(detail.Position())

	for _, area := range footprint {
		if area.Min.X < -42 {
			t.Fatalf("the footprint %v goes back beyond the origin", footprint)
		}
	}
}

func TestTheDragonsAreSeenWhileTheirBodyIsWithinSightAndNoLongerAfter(t *testing.T) {
	const sight = 512
	body := state.Vec{}
	seen := func(distance int32) bool {
		detail := theDragonsAt(distance)
		return zonelayer.SeesFootprint(body, sight, detail.Footprint(detail.Position()))
	}

	// the head is at 600 and the body from 392: the nearest square is within 512 of the caster
	if !seen(600) {
		t.Fatal("the dragons whose body is within sight are not seen")
	}
	// the head is at 665: the end of the body is at 457 (within 512)
	if !seen(665) {
		t.Fatal("the dragons at the end of the longest range are not seen")
	}
	if seen(800) {
		t.Fatal("the dragons whose whole body is out of sight are seen")
	}
}

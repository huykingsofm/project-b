package event

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CharacterEntered says a character got a body in the zonelayer, which is of the zone it names. It
// carries all that anyone who sees the body is told of it, since it is how they come to know it.
type CharacterEntered struct {
	EntityID    state.EntityID
	CharacterID state.CharacterID
	ZoneID      sim.StateID
	Name        string
	Pos         state.Vec
	Radius      int32                // of the body
	Health      int32                // of the body
	Energy      int32                // of the body
	Stamina     int32                // in units
	Gait        state.Gait           // how it goes
	Stats       state.CharacterStats // the public ones only; the others are 0
	Facing      state.Facing
	Group       state.Group   // the group that the character is in, with ID 0 when it is in none
	Species     state.Species // what the character is
	Form        state.FormID  // the form of its species that it is in
	Skills      state.Skills  // the skills that the character owns
	LookID      state.LookID  // the look that its player chose
	MajorRealm  uint8         // its major realm, which with the look gives its body
	// the kind of the weapon that it wears, 0 for none (Character.WeaponItemID)
	WeaponItemID state.ItemID
	Footprint    state.Footprint  // what the body covers
	Visibility   state.Visibility // who is told of the body
}

func (CharacterEntered) ID() ID { return CharacterEnteredID }

// Audience is whoever can see the body where it appeared.
func (event CharacterEntered) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Footprint...)
}

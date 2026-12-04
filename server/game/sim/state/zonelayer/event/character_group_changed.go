package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CharacterGroupChanged says what the other characters of a group know of a character is now this:
// the stats that its group shares (the others are 0) and its progress. The characters of the group
// are told wherever they are in the zonelayer, in sight or not.
type CharacterGroupChanged struct {
	CharacterID state.CharacterID
	GroupID     state.GroupID
	Stats       state.CharacterStats
	Progress    state.CharacterProgress
	// Members are the characters that are told: the ones of the group in the zonelayer, but this
	// one
	Members []state.CharacterID
}

func (CharacterGroupChanged) ID() ID { return CharacterGroupChangedID }

// Audience is the other characters of the group.
func (event CharacterGroupChanged) Audience() state.Audience {
	return state.AudienceCharacters(event.Members...)
}

// CharacterGroupLeft says a character is no longer one of a group that the characters in Members
// are in: it left the zonelayer, so what they knew of it is no longer true.
type CharacterGroupLeft struct {
	CharacterID state.CharacterID
	GroupID     state.GroupID
	Members     []state.CharacterID
}

func (CharacterGroupLeft) ID() ID { return CharacterGroupLeftID }

// Audience is the other characters of the group.
func (event CharacterGroupLeft) Audience() state.Audience {
	return state.AudienceCharacters(event.Members...)
}

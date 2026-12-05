package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// ChatMessageSent says a message was sent in the zonelayer.
type ChatMessageSent struct {
	FromID state.CharacterID
	Text   string
	// SentAtUnixMs is when it was sent, in milliseconds since 1970 (0: the engine has no clock)
	SentAtUnixMs uint64
}

func (ChatMessageSent) ID() ID { return ChatMessageSentID }

// Audience is everyone in the zonelayer.
func (ChatMessageSent) Audience() state.Audience { return state.AudienceEveryone() }

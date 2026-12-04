package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

const magicFocusSkillName = "magic_focus"

// MagicFocusSkill is a passive skill, sample content (R2): it is never cast, has no cooldown, and
// what it does is the modifiers that the item that taught it gives while the character has it
// (`item.magic_focus.modifiers`). It holds nothing.
type MagicFocusSkill struct{}

func newMagicFocusSkill(string, config.ReadOnlySnapshot) state.Skill { return MagicFocusSkill{} }

func decodeMagicFocusSkill(reader *binary.Reader) (state.Skill, error) {
	return MagicFocusSkill{}, reader.Err()
}

func (MagicFocusSkill) ID() state.SkillID { return MagicFocusSkillID }

// Castable is false: the skill works by being owned.
func (MagicFocusSkill) Castable() bool { return false }

// ReadyAtTick is 0: the skill is never used, so it never waits.
func (MagicFocusSkill) ReadyAtTick() uint64 { return 0 }

// WithReadyAtTick is the skill itself, which has no cooldown.
func (skill MagicFocusSkill) WithReadyAtTick(uint64) state.Skill { return skill }

// Clone returns the skill itself: it holds nothing.
func (skill MagicFocusSkill) Clone() state.Skill { return skill }

// Encode writes nothing: the skill has no field.
func (MagicFocusSkill) Encode(*binary.Writer) {}

// Hash adds nothing: the skill has no field.
func (MagicFocusSkill) Hash(*sim.Hasher) {}

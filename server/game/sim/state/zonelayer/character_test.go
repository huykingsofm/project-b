package zonelayer_test

import (
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

func playedCharacter() zonelayer.Character {
	character, err := zonelayer.NewCharacter(
		7, "Binh Nguyên", state.CharacterStats{MaxHealth: 100, SpeedPerSecond: 250, Radius: 256})
	if err != nil {
		panic(err)
	}
	character.SetHealth(80)
	character.SetPlayerID(31)
	character.SetLookID(4)
	character.SetSkills(state.Skills{action.NewNormalAttackSkill(64, 10_000, 1_000)})
	return character
}

func TestACharacterComesBackAsItWasWrittenWithItsSkills(t *testing.T) {
	character := playedCharacter()
	var writer binary.Writer
	character.Encode(&writer)
	reader := binary.NewReader(writer.B)
	got, err := zonelayer.DecodeCharacter(reader, 1, action.SkillDecoder{})
	if err != nil || reader.Left() != 0 || !reflect.DeepEqual(got, character) {
		t.Fatalf("got %+v, error %v, %d left; want %+v", got, err, reader.Left(), character)
	}
}

func TestACharacterCutOffOrWithASkillThatIsNoneIsAnErrorAndNeverAPanic(t *testing.T) {
	var writer binary.Writer
	playedCharacter().Encode(&writer)
	for cut := range len(writer.B) {
		cutReader := binary.NewReader(writer.B[:cut])
		if _, err := zonelayer.DecodeCharacter(cutReader, 1, action.SkillDecoder{}); err == nil {
			t.Fatalf("cut at %d of %d bytes was read", cut, len(writer.B))
		}
	}
	var big binary.Writer
	big.Uvarint(1)
	big.String("x")
	big.Uvarint(0) // no player
	big.Uvarint(0) // no look
	for range 4 {  // health, radius, speed and sight
		big.Varint(1)
	}
	big.Uvarint(0) // no order
	for range 3 {  // the most health, the attack and the defense
		big.Varint(1)
	}
	big.Uvarint(1)     // one skill
	big.Uvarint(70000) // that is none
	big.Uvarint(0)     // no group
	big.Bool(false)
	big.Uvarint(0) // a person
	big.Uvarint(0) // no spawner
	big.Uvarint(0) // no corpse
	new(state.AutoMode).Encode(&big)
	bigReader := binary.NewReader(big.B)
	if _, err := zonelayer.DecodeCharacter(bigReader, 1, action.SkillDecoder{}); err == nil {
		t.Fatal("a skill that is none was read")
	}
}

func TestAMonsterComesBackAsItWasWrittenWithItsSpeciesSpawnerAndWhatItDoesByItself(t *testing.T) {
	template := state.CharacterTemplate{
		Species: state.SpeciesRabbit,
		Stats: state.CharacterStats{
			MaxHealth: 10, PhysicalAttack: 5, PhysicalDefense: 1, SpeedPerSecond: 120, Radius: 16,
			Visibility: state.VisibleToAll,
		},
		Skills:      state.Skills{action.NewNormalAttackSkill(48, 8000, 16_000)},
		CorpseTicks: 100,
		Auto: state.AutoMode{
			Enabled: true, PatrolRange: 192, ActivityRange: 512, EngageRange: 256, ChaseRange: 384,
			TargetKinds: state.TargetOtherGroups | state.TargetPlayers, ReactionTicks: 20,
		},
	}
	character, err := zonelayer.NewCharacterOfTemplate(
		9, template, state.Group{ID: 3, ShareSight: true}, 2,
	)
	if err != nil {
		t.Fatal(err)
	}
	character.SetAutoHome(state.Vec{X: 700, Y: -40})
	var writer binary.Writer
	character.Encode(&writer)
	got, err := zonelayer.DecodeCharacter(binary.NewReader(writer.B), 1, action.SkillDecoder{})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, character) {
		t.Fatalf("the monster comes back as %+v, want %+v", got, character)
	}
	if got.Species() != state.SpeciesRabbit || got.SpawnerID() != 2 ||
		got.Auto().Home != (state.Vec{X: 700, Y: -40}) {
		t.Fatalf("the monster is %+v", got)
	}
}

func TestACharacterThatDoesNothingByItselfHasNoHomeToSet(t *testing.T) {
	character := playedCharacter()
	character.SetAutoHome(state.Vec{X: 5, Y: 5})
	if character.Auto().Home != (state.Vec{}) {
		t.Fatalf("a person got the home %v", character.Auto().Home)
	}
}

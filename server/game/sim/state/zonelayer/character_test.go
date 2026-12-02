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
	c, err := zonelayer.NewCharacter(
		7, "Binh Nguyên", state.CharacterStats{MaxHealth: 100}, 250, 256,
	)
	if err != nil {
		panic(err)
	}
	c.SetHealth(80)
	c.SetPlayerID(31)
	c.SetSkills(state.Skills{action.NewNormalAttackSkill(64, 10_000, 1_000)})
	return c
}

func TestACharacterComesBackAsItWasWrittenWithItsSkills(t *testing.T) {
	c := playedCharacter()
	var w binary.Writer
	c.Encode(&w)
	r := binary.NewReader(w.B)
	got, err := zonelayer.DecodeCharacter(r, 1, action.SkillDecoder{})
	if err != nil || r.Left() != 0 || !reflect.DeepEqual(got, c) {
		t.Fatalf("got %+v, error %v, %d left; want %+v", got, err, r.Left(), c)
	}
}

func TestACharacterCutOffOrWithASkillThatIsNoneIsAnErrorAndNeverAPanic(t *testing.T) {
	var w binary.Writer
	playedCharacter().Encode(&w)
	for cut := range len(w.B) {
		cutReader := binary.NewReader(w.B[:cut])
		if _, err := zonelayer.DecodeCharacter(cutReader, 1, action.SkillDecoder{}); err == nil {
			t.Fatalf("cut at %d of %d bytes was read", cut, len(w.B))
		}
	}
	var big binary.Writer
	big.Uvarint(1)
	big.String("x")
	big.Uvarint(0) // no player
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
		Species: state.SpeciesRabbit, Name: "Thỏ", SpeedPerSecond: 120, Radius: 16,
		Stats:       state.CharacterStats{MaxHealth: 10, Attack: 5, Defense: 1},
		Skills:      state.Skills{action.NewNormalAttackSkill(48, 8000, 16_000)},
		CorpseTicks: 100, Visibility: state.VisibleToAll,
		Auto: state.AutoMode{
			Enabled: true, PatrolRange: 192, ActivityRange: 512, EngageRange: 256, ChaseRange: 384,
			TargetKinds: state.TargetOtherGroups | state.TargetPlayers, ReactionTicks: 20,
		},
	}
	c, err := zonelayer.NewCharacterOfTemplate(
		9, template, state.Group{ID: 3, ShareSight: true}, 2,
	)
	if err != nil {
		t.Fatal(err)
	}
	c.SetAutoHome(state.Vec{X: 700, Y: -40})
	var w binary.Writer
	c.Encode(&w)
	got, err := zonelayer.DecodeCharacter(binary.NewReader(w.B), 1, action.SkillDecoder{})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, c) {
		t.Fatalf("the monster comes back as %+v, want %+v", got, c)
	}
	if got.Species() != state.SpeciesRabbit || got.SpawnerID() != 2 ||
		got.Auto().Home != (state.Vec{X: 700, Y: -40}) {
		t.Fatalf("the monster is %+v", got)
	}
}

func TestACharacterThatDoesNothingByItselfHasNoHomeToSet(t *testing.T) {
	c := playedCharacter()
	c.SetAutoHome(state.Vec{X: 5, Y: 5})
	if c.Auto().Home != (state.Vec{}) {
		t.Fatalf("a person got the home %v", c.Auto().Home)
	}
}

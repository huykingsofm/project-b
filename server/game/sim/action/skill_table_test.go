package action_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/testkit"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

func TestTheNormalAttackIsMadeFromTheConfigurationWithTheDefaultsForWhatIsNotSaid(t *testing.T) {
	configuration := testkit.ConfigSnapshotWith(t, map[string]string{
		"monster.mouse.skill.normal_attack.range_units":           "48",
		"monster.mouse.skill.normal_attack.cooldown_milliseconds": "1500",
	})
	made, known := action.NewSkill("normal_attack", "monster.mouse", configuration)
	if !known {
		t.Fatal("the normal attack is not a known skill")
	}
	want := action.NewNormalAttackSkill(48, state.BasisPointsPerWhole, 1_500)
	if !reflect.DeepEqual(made, want) {
		t.Fatalf("made %+v, want %+v: the damage scale is not said, so it is the whole", made, want)
	}
}

func TestANameThatIsNoSkillIsSaidSo(t *testing.T) {
	configuration := testkit.ConfigSnapshot(t)
	if made, known := action.NewSkill("fireball", "monster.rabbit", configuration); known {
		t.Fatalf("made %+v for a name that is no skill", made)
	}
	want := []string{"dragon_flight", "magic_focus", "normal_attack"}
	if got := action.SkillNames(); !slices.Equal(got, want) {
		t.Fatalf("the names are %v, want %v", got, want)
	}
	if _, known := action.SkillIDByName("fireball"); known {
		t.Fatal("fireball has a number")
	}
}

func TestEverySkillAndItemIsFoundByItsName(t *testing.T) {
	for _, name := range action.SkillNames() {
		id, known := action.SkillIDByName(name)
		made, _ := action.NewSkill(name, "player", testkit.ConfigSnapshot(t))
		if !known || id != made.ID() {
			t.Errorf("the skill %q has the number %d, %v; it is made with %d", name, id, known,
				made.ID())
		}
	}
	names := action.ItemNames()
	if len(names) != 12 || !slices.IsSorted(names) || names[0] != "belt" {
		t.Fatalf("the names of the items are %v", names)
	}
	for _, name := range names {
		if _, known := action.ItemIDByName(name); !known {
			t.Errorf("the item %q has no number", name)
		}
	}
}

func TestTheKindsOfItemTellTheGroupTheSlotAndTheSkillInTheOrderOfTheirNumbers(t *testing.T) {
	kinds := action.ItemKinds()
	if len(kinds) != len(action.ItemNames()) {
		t.Fatalf("%d kinds for %d names", len(kinds), len(action.ItemNames()))
	}
	want := map[state.ItemID]state.ItemKind{
		action.SwordItemID: {ItemID: action.SwordItemID, Group: state.EquipmentItemGroup},
		action.CapeItemID: {
			ItemID: action.CapeItemID, Group: state.EquipmentItemGroup, EquipmentSlot: 2,
		},
		action.DragonFlightItemID: {
			ItemID: action.DragonFlightItemID, Group: state.ActiveSkillItemGroup,
			SkillID: action.DragonFlightSkillID,
		},
		action.MagicFocusItemID: {
			ItemID: action.MagicFocusItemID, Group: state.PassiveSkillItemGroup,
			SkillID: action.MagicFocusSkillID,
		},
		action.HealingPillItemID: {ItemID: action.HealingPillItemID, Group: state.UsableItemGroup},
		action.RabbitFurItemID:   {ItemID: action.RabbitFurItemID, Group: state.MaterialItemGroup},
	}
	for index, kind := range kinds {
		if index > 0 && kinds[index-1].ItemID >= kind.ItemID {
			t.Fatalf("the kinds are not in the order of their numbers: %v", kinds)
		}
		if wanted, listed := want[kind.ItemID]; listed && kind != wanted {
			t.Errorf("the kind %d is %+v, want %+v", kind.ItemID, kind, wanted)
		}
	}
}

func TestSkillsReadBackAsTheyWereWrittenWithTheirCooldown(t *testing.T) {
	dragonFlight, _ := action.NewSkill("dragon_flight", "player", testkit.ConfigSnapshot(t))
	skills := state.Skills{
		action.NewNormalAttackSkill(48, 8_000, 1_500).WithReadyAtTick(9),
		dragonFlight.WithReadyAtTick(7), action.MagicFocusSkill{},
	}
	var writer binary.Writer
	skills.Encode(&writer)
	reader := binary.NewReader(writer.B)
	got, err := state.DecodeSkills(reader, action.SkillDecoder{})
	if err != nil || reader.Left() != 0 {
		t.Fatalf("error %v, %d bytes left", err, reader.Left())
	}
	if !reflect.DeepEqual(got, skills) {
		t.Fatalf("read %+v, want %+v", got, skills)
	}
}

func TestBytesThatAreCutOrNameNoSkillAreRefused(t *testing.T) {
	var writer binary.Writer
	state.Skills{action.NewNormalAttackSkill(48, 8_000, 1_500)}.Encode(&writer)
	for cut := range len(writer.B) {
		if _, err := state.DecodeSkills(
			binary.NewReader(writer.B[:cut]), action.SkillDecoder{},
		); err == nil {
			t.Fatalf("the bytes cut to %d of %d were read", cut, len(writer.B))
		}
	}
	unknown := binary.Writer{}
	unknown.Uvarint(1)
	unknown.Uvarint(99)
	if _, err := state.DecodeSkills(
		binary.NewReader(unknown.B), action.SkillDecoder{},
	); err == nil {
		t.Fatal("the number 99 was read as a skill")
	}
}

func TestReplacedSwapsTheSkillOfTheSameKindAndLeavesTheOriginalAlone(t *testing.T) {
	original := state.Skills{action.NewNormalAttackSkill(48, 8_000, 1_500)}
	replacement := action.NewNormalAttackSkill(64, 10_000, 1_000)
	replaced := original.Replaced(replacement)
	if got, _ := replaced.ByID(action.NormalAttackSkillID); !reflect.DeepEqual(got, replacement) {
		t.Fatalf("the skill is %+v, want %+v", got, replacement)
	}
	if got, _ := original.ByID(action.NormalAttackSkillID); reflect.DeepEqual(got, replacement) {
		t.Fatal("the original list was changed")
	}
	if got := (state.Skills(nil)).Replaced(replacement); len(got) != 0 {
		t.Fatalf("a list with no such skill gained %+v", got)
	}
}

func TestTheHashOfSkillsFollowsTheCooldownThatIsLeft(t *testing.T) {
	hashOf := func(skills state.Skills) uint64 {
		hasher := sim.NewHasher()
		skills.Hash(&hasher)
		return hasher.Sum()
	}
	ready := action.NewNormalAttackSkill(64, 10_000, 1_000)
	if hashOf(state.Skills{ready}) != hashOf(state.Skills{ready.Clone()}) {
		t.Fatal("a clone hashes differently from its original")
	}
	fasterOne := action.NewNormalAttackSkill(64, 10_000, 900)
	if hashOf(state.Skills{ready}) == hashOf(state.Skills{fasterOne}) {
		t.Fatal("a skill with another cooldown hashes the same")
	}
}

package action_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/testkit"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

func TestEverySkillReadsItsNumbersFromTheConfigurationOfTheSkill(t *testing.T) {
	configuration := testkit.ConfigSnapshotWith(t, map[string]string{
		"skills.normal_attack.min_range_units": "30",
	})
	numbers, known := action.SkillNumberViews("normal_attack", configuration)
	want := []action.SkillNumberView{
		{Name: "skills.normal_attack.min_range_units", Value: 30},
		{Name: "skills.normal_attack.damage_scale_basis_points", Value: 10_000},
		{Name: "skills.normal_attack.cooldown_milliseconds", Value: 16_000},
	}
	if !known || !slices.Equal(numbers, want) {
		t.Fatalf("the numbers of the normal attack are %+v, %v: want %+v", numbers, known, want)
	}
	if _, known := action.SkillNumberViews("fireball", configuration); known {
		t.Fatal("fireball has numbers")
	}
	for _, name := range action.SkillNames() {
		numbers, _ := action.SkillNumberViews(name, configuration)
		for _, number := range numbers {
			if !strings.HasPrefix(number.Name, "skills."+name+".") {
				t.Errorf("the skill %q reads %q, which is not one of its own", name, number.Name)
			}
		}
	}
}

func TestANameThatIsNoSkillIsSaidSo(t *testing.T) {
	if made, known := action.NewSkill("fireball"); known {
		t.Fatalf("made %+v for a name that is no skill", made)
	}
	want := []string{
		"dragon_flight", "magic_focus", "normal_attack",
	}
	if got := action.SkillNames(); !slices.Equal(got, want) {
		t.Fatalf("the names are %v, want %v", got, want)
	}
	if _, known := action.SkillIDByName("fireball"); known {
		t.Fatal("fireball has a number")
	}
	if action.SkillCastable(action.MagicFocusSkillID) || !action.SkillCastable(
		action.NormalAttackSkillID,
	) {
		t.Fatal("magic focus is cast, or the normal attack is not")
	}
}

func TestEverySkillAndItemIsFoundByItsName(t *testing.T) {
	for _, name := range action.SkillNames() {
		id, known := action.SkillIDByName(name)
		made, _ := action.NewSkill(name)
		if !known || id != made.ID || made.ReadyAtTick != 0 {
			t.Errorf("the skill %q has the number %d, %v; it is made as %+v", name, id, known,
				made)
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
	skills := state.Skills{
		{ID: action.NormalAttackSkillID, ReadyAtTick: 9},
		{ID: action.DragonFlightSkillID, ReadyAtTick: 7},
		{ID: action.MagicFocusSkillID},
	}
	var writer binary.Writer
	skills.Encode(&writer)
	reader := binary.NewReader(writer.B)
	got, err := state.DecodeSkills(reader)
	if err != nil || reader.Left() != 0 {
		t.Fatalf("error %v, %d bytes left", err, reader.Left())
	}
	if !slices.Equal(got, skills) {
		t.Fatalf("read %+v, want %+v", got, skills)
	}
	for cut := range len(writer.B) {
		if _, err := state.DecodeSkills(binary.NewReader(writer.B[:cut])); err == nil {
			t.Fatalf("the bytes cut to %d of %d were read", cut, len(writer.B))
		}
	}
}

func TestReplacedSwapsTheSkillOfTheSameKindAndLeavesTheOriginalAlone(t *testing.T) {
	original := state.Skills{{ID: action.NormalAttackSkillID, ReadyAtTick: 3}}
	replacement := state.Skills{{ID: action.NormalAttackSkillID, ReadyAtTick: 8}}[0]
	replaced := original.Replaced(replacement)
	if got, _ := replaced.ByID(action.NormalAttackSkillID); got != replacement {
		t.Fatalf("the skill is %+v, want %+v", got, replacement)
	}
	if got, _ := original.ByID(action.NormalAttackSkillID); got == replacement {
		t.Fatal("the original list was changed")
	}
	if got := (state.Skills(nil)).Replaced(replacement); len(got) != 0 {
		t.Fatalf("a list with no such skill gained %+v", got)
	}
}

func TestTheHashOfSkillsFollowsTheTickTheyAreReady(t *testing.T) {
	hashOf := func(skills state.Skills) uint64 {
		hasher := sim.NewHasher()
		skills.Hash(&hasher)
		return hasher.Sum()
	}
	ready := state.Skills{{ID: action.NormalAttackSkillID, ReadyAtTick: 10}}
	if hashOf(ready) != hashOf(ready.Clone()) {
		t.Fatal("a clone hashes differently from its original")
	}
	later := state.Skills{{ID: action.NormalAttackSkillID, ReadyAtTick: 11}}
	if hashOf(ready) == hashOf(later) {
		t.Fatal("a skill ready at another tick hashes the same")
	}
}

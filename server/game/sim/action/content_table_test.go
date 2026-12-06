package action_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/testkit"
	"github.com/huykingsofm/project-b/shared/text"
)

func TestEveryItemSkillStatSlotAndKindOfDamageIsAThingOfTheContent(t *testing.T) {
	things := action.ContentThings(testkit.ConfigSnapshot(t))
	namesOf := func(kind string) []string {
		var names []string
		numbers := map[uint32]bool{}
		for _, thing := range things {
			if thing.Kind != kind {
				continue
			}
			if numbers[thing.Number] {
				t.Errorf("two things of the kind %q have the number %d", kind, thing.Number)
			}
			numbers[thing.Number] = true
			names = append(names, thing.Name)
		}
		slices.Sort(names)
		return names
	}
	for _, c := range []struct {
		kind string
		want []string
	}{
		{"item", action.ItemNames()},
		{"skill", action.SkillNames()},
		{"equipment_slot", []string{
			"belt", "boots", "bracers", "cape", "hat", "necklace", "outfit", "weapon",
		}},
		{"damage_kind", []string{"magic", "physical"}},
		{"realm", []string{
			"foundation", "golden_core", "mortal", "nascent_soul", "qi_refining",
			"spirit_transformation",
		}},
	} {
		if got := namesOf(c.kind); !slices.Equal(got, c.want) {
			t.Errorf("the things of the kind %q are %v, want %v", c.kind, got, c.want)
		}
	}
	if stats := namesOf("stat"); !slices.Contains(stats, "magic_attack") {
		t.Errorf("the stats are %v, with no magic_attack", stats)
	}
}

func TestTheThingsOfTheContentHaveThePropertiesThatTheConfigurationGivesThem(t *testing.T) {
	configuration := testkit.ConfigSnapshotWith(t, map[string]string{
		"item.sword.modifiers": `[{"stat":"physical_attack","amount":10}]`,
		"item.boots.modifiers": `[{"stat":"walk_speed_per_second","amount":500,` +
			`"kind":"basis_points"}]`,
		"item.magic_focus.modifiers":                 `[{"stat":"magic_attack","amount":10}]`,
		"item.healing_pill.heal":                     "50",
		"item.healing_pill.cooldown_milliseconds":    "5000",
		"item.healing_pill.stack_limit":              "20",
		"skills.dragon_flight.range_units":           "400",
		"skills.normal_attack.cooldown_milliseconds": "900",
		"skills.normal_attack.min_range_units":       "48",
		"item.sword.attack_range_units":              "16",
	})
	type property struct {
		name  string
		value string
		shown bool
	}
	describe := func(value text.Value) string {
		switch value.Kind() {
		case text.QuantityValueKind:
			return value.Unit() + ":" + strconv.FormatInt(value.Amount(), 10)
		case text.ThingValueKind:
			return value.ThingKind() + ":" + value.ThingName()
		}
		return "?"
	}
	propertiesOf := func(kind, name string) []property {
		for _, thing := range action.ContentThings(configuration) {
			if thing.Kind == kind && thing.Name == name {
				var got []property
				for _, each := range thing.Properties {
					got = append(got, property{each.Name, describe(each.Value), each.Shown})
				}
				return got
			}
		}
		t.Fatalf("no %s %q", kind, name)
		return nil
	}
	for _, c := range []struct {
		kind, name string
		want       []property
	}{
		{"item", "sword", []property{
			{"physical_attack", "points:10", true}, {"slot", "equipment_slot:weapon", true},
			{"attack_range", "units:16", true},
		}},
		{"item", "boots", []property{
			{"walk_speed_per_second", "basis_points:500", true}, {"slot", "equipment_slot:boots",
				true},
		}},
		{"item", "dragon_flight", []property{{"skill", "skill:dragon_flight", true}}},
		{"item", "healing_pill", []property{
			{"heal", "health:50", true}, {"cooldown", "milliseconds:5000", true},
			{"stack_limit", "count:20", false},
		}},
		{"skill", "magic_focus", []property{{"magic_attack", "points:10", true}}},
		{"skill", "normal_attack", []property{
			{"range", "units:48", true},
			{"scale", "basis_points:10000", false}, {"cooldown", "milliseconds:900", true},
			{"damage", "damage_kind:physical", false},
		}},
	} {
		if got := propertiesOf(c.kind, c.name); !slices.Equal(got, c.want) {
			t.Errorf("the %s %q has %v, want %v", c.kind, c.name, got, c.want)
		}
	}
	flight := propertiesOf("skill", "dragon_flight")
	if flight[0] != (property{"range", "units:400", true}) ||
		!slices.Contains(flight, property{"damage", "damage_kind:magic", false}) ||
		!slices.Contains(flight, property{"broken_cooldown", "milliseconds:1500", false}) {
		t.Errorf("the dragon flight has %v", flight)
	}
}

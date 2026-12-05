package text_test

import (
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/shared/testing/aliasing"
	"github.com/huykingsofm/project-b/shared/text"
)

// aText is a text with a parameter of each kind, one of them a text of its own.
func aText() text.Text {
	reward := text.Text{Key: "reward.item", Params: []text.Param{
		{Name: "item", Value: text.Thing("item", "healing_pill")},
		{Name: "count", Value: text.Quantity(3, "count")},
	}}
	return text.Text{Key: "notice.reward", Params: []text.Param{
		{Name: "player", Value: text.Raw("Huy")},
		{Name: "reward", Value: text.Nested(reward)},
	}}
}

func TestATextAndAThingOfTheContentAreValuesOrHaveAClone(t *testing.T) {
	kinds := []reflect.Type{reflect.TypeFor[text.Text](), reflect.TypeFor[text.ContentThing]()}
	for _, kind := range kinds {
		if err := aliasing.CheckCloneable(kind, aliasing.Rules{}); err != nil {
			t.Fatal(err)
		}
	}
	original := aText()
	if err := aliasing.Disjoint(original, original.Clone()); err != nil {
		t.Fatal(err)
	}
	thing := text.ContentThing{Kind: "skill", Number: 2, Name: "dragon_flight",
		Properties: []text.Property{{Name: "damage", Value: text.Nested(original), Shown: true}}}
	if err := aliasing.Disjoint(thing, thing.Clone()); err != nil {
		t.Fatal(err)
	}
}

func TestEachKindOfValueGivesBackWhatItWasMadeOf(t *testing.T) {
	params := aText().Params
	reward := params[1].Value.NestedText()
	if params[0].Value.Kind() != text.RawValueKind || params[0].Value.RawWord() != "Huy" ||
		params[1].Value.Kind() != text.TextValueKind || reward.Key != "reward.item" {
		t.Fatalf("the params are %+v", params)
	}
	item, count := reward.Params[0].Value, reward.Params[1].Value
	if item.Kind() != text.ThingValueKind || item.ThingKind() != "item" ||
		item.ThingName() != "healing_pill" || count.Kind() != text.QuantityValueKind ||
		count.Amount() != 3 || count.Unit() != "count" {
		t.Fatalf("the reward is %+v", reward)
	}
	if empty := text.Raw("x").NestedText(); empty.Key != "" || empty.Params != nil {
		t.Fatal("a raw value gives a text")
	}
}

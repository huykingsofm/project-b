package review

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/shared/text"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
	"github.com/huykingsofm/project-b/tools/worldpush/worldart"
	"github.com/huykingsofm/project-b/tools/worldpush/worldtext"
)

// effectBranch is the branch of the pictures of the effects of the skills.
const effectBranch = "effect/skill/"

// Number is a number of a skill, the same whoever owns it: its key in the configuration
// (`skills.<skill>.<field>`), its field, the value it takes, and whether the world file gives it
// (a number that it does not give is 0).
type Number struct {
	Key        string `json:"key"`
	Field      string `json:"field"`
	Value      int32  `json:"value"`
	Configured bool   `json:"configured"`
}

// Property is a property that the description of a skill is given, written as a word.
type Property struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Shown bool   `json:"shown"`
}

// Activity is a kind of activity: its number, its name, the tags that it declares, and whether it
// settles something when it is broken.
type Activity struct {
	ID                int      `json:"id"`
	Name              string   `json:"name"`
	Tags              []string `json:"tags"`
	SettlesWhenBroken bool     `json:"settlesWhenBroken"`
}

// Item is a kind of item that teaches a skill: its name, the key of its name and of its icon.
type Item struct {
	Name    string `json:"name"`
	NameKey string `json:"nameKey"`
	Icon    string `json:"icon,omitempty"`
}

// Skill is a skill of the game as the page shows it.
type Skill struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Castable bool   `json:"castable"`
	// NameKey and DescriptionKey are the keys of its words
	NameKey        string `json:"nameKey"`
	DescriptionKey string `json:"descriptionKey"`
	// Icon is the key of the picture of its icon, none when the art names none
	Icon string `json:"icon,omitempty"`
	// Numbers are its numbers, which every owner reads, and Owners the ones that own it: a player,
	// since every skill is taught to players by an item, and each species of monster that has it
	Numbers    []Number   `json:"numbers"`
	Owners     []string   `json:"owners"`
	Properties []Property `json:"properties"`
	// Activity is the kind of activity that it starts, none for a skill that is instant
	Activity *Activity `json:"activity,omitempty"`
	// Effects are the keys of the pictures of its effects, the ones under effect/skill/ that are
	// named after it
	Effects []string `json:"effects"`
	// TaughtBy are the kinds of item that teach it
	TaughtBy []Item `json:"taughtBy"`
}

// Skills is what the page is given of the skills: each skill, and the words of each language by
// their keys, which the page finds the names and the descriptions in (worldtext.NameKey).
type Skills struct {
	Skills    []Skill                      `json:"skills"`
	Languages map[string]map[string]string `json:"languages"`
}

// SkillsOf reads every skill of the game as the world has it: its words in each language, its
// icon, its numbers and its owners, the properties
// that a description is given, the activity that it starts with its tags, the pictures of its
// effects and the items that teach it.
func SkillsOf(world *worldfile.File) (Skills, error) {
	document := world.ConfigDocument()
	store, err := config.NewStore(document)
	if err != nil {
		return Skills{}, fmt.Errorf("the config of the world file: %w", err)
	}
	configuration := store.Snapshot()
	art, err := worldart.Load(world)
	if err != nil {
		return Skills{}, err
	}
	catalog := art.Catalog(func(source medium.Source) string { return FilesPrefix + source.Path })
	words, err := worldtext.Load(world)
	if err != nil {
		return Skills{}, err
	}
	properties := map[string][]Property{}
	for _, thing := range action.ContentThings(configuration) {
		if thing.Kind == "skill" {
			properties[thing.Name] = propertiesOf(thing.Properties)
		}
	}
	activities := map[string]Activity{}
	for _, kind := range action.ActivityKindViews() {
		activities[kind.Name] = Activity{
			ID: int(kind.ID), Name: kind.Name, Tags: kind.Tags,
			SettlesWhenBroken: kind.SettlesWhenBroken,
		}
	}
	skills := Skills{Languages: words.Words()}
	for _, name := range action.SkillNames() {
		skill, err := skillOf(name, configuration, document, catalog, properties, activities)
		if err != nil {
			return Skills{}, err
		}
		skills.Skills = append(skills.Skills, skill)
	}
	slices.SortFunc(skills.Skills, func(a, b Skill) int { return a.ID - b.ID })
	return skills, nil
}

func skillOf(
	name string, configuration config.ReadOnlySnapshot, document map[string]string,
	catalog worldart.Catalog, properties map[string][]Property, activities map[string]Activity,
) (Skill, error) {
	skillID, _ := action.SkillIDByName(name)
	skill := Skill{
		ID: int(skillID), Name: name, Castable: action.SkillCastable(skillID),
		NameKey:        worldtext.NameKey("skill", name),
		DescriptionKey: worldtext.DescriptionKey("skill", name),
		Numbers:        []Number{},
		Owners:         ownersOf(name, configuration),
		Properties:     properties[name],
		Effects:        []string{},
		TaughtBy:       []Item{},
	}
	if art, found := catalog.Skills[strconv.Itoa(skill.ID)]; found {
		skill.Icon = art.Icon
	}
	// a kind of activity that a skill starts is named after the skill
	if activity, found := activities[name]; found {
		skill.Activity = &activity
	}
	numbers, _ := action.SkillNumberViews(name, configuration)
	for _, number := range numbers {
		_, configured := document[number.Name]
		skill.Numbers = append(skill.Numbers, Number{
			Key: number.Name, Field: strings.TrimPrefix(number.Name, "skills."+name+"."),
			Value: number.Value, Configured: configured,
		})
	}
	effectPrefix := effectBranch + strings.ReplaceAll(name, "_", "-")
	for key := range catalog.Pictures {
		if key == effectPrefix || strings.HasPrefix(key, effectPrefix+"-") {
			skill.Effects = append(skill.Effects, key)
		}
	}
	slices.Sort(skill.Effects)
	for _, kind := range action.ItemKinds() {
		if kind.SkillID != skillID {
			continue
		}
		item := Item{NameKey: worldtext.NameKey("item", "")}
		for _, itemName := range action.ItemNames() {
			if id, _ := action.ItemIDByName(itemName); id == kind.ItemID {
				item.Name = itemName
			}
		}
		item.NameKey = worldtext.NameKey("item", item.Name)
		if art, found := catalog.Items[strconv.Itoa(int(kind.ItemID))]; found {
			item.Icon = art.Icon
		}
		skill.TaughtBy = append(skill.TaughtBy, item)
	}
	return skill, nil
}

// ownersOf are the ones that own the skill: a player, since every skill is taught to players by an
// item, and each species of monster whose list of skills names it, as `monster.<species>`.
func ownersOf(name string, configuration config.ReadOnlySnapshot) []string {
	owners := []string{"player"}
	for _, species := range worldfile.SpeciesNames() {
		prefix := "monster." + species
		skills := config.Lazy(configuration, prefix+".skills", parseNames, nil)
		if slices.Contains(skills, name) {
			owners = append(owners, prefix)
		}
	}
	return owners
}

func parseNames(value string) ([]string, error) {
	var names []string
	err := json.Unmarshal([]byte(value), &names)
	return names, err
}

func propertiesOf(properties []text.Property) []Property {
	out := make([]Property, 0, len(properties))
	for _, property := range properties {
		out = append(out, Property{
			Name: property.Name, Value: valueWord(property.Value), Shown: property.Shown,
		})
	}
	return out
}

// valueWord is a value of a property written as a word: a quantity with its unit, a thing as its
// kind and name, a nested text as its key.
func valueWord(value text.Value) string {
	switch value.Kind() {
	case text.QuantityValueKind:
		return strconv.FormatInt(value.Amount(), 10) + " " + value.Unit()
	case text.ThingValueKind:
		return value.ThingKind() + " " + value.ThingName()
	case text.TextValueKind:
		return "(" + value.NestedText().Key + ")"
	default:
		return value.RawWord()
	}
}

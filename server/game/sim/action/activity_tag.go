package action

// The tags of the activities. A tag either names what an activity is, or says what it does to
// another that comes while it runs; a walk, a skill and an attack read the tags of what runs and
// decide what they do themselves (activity.go). A new tag is added at the end.
const (
	// ActivityTagMove is a walk.
	ActivityTagMove ActivityTag = iota
	// ActivityTagSkill is a skill that a character casts.
	ActivityTagSkill
	// ActivityTagRooted is an activity in which the character cannot walk: a walk is refused.
	ActivityTagRooted
	// ActivityTagBusy is an activity in which no skill or attack is cast: they are refused.
	ActivityTagBusy
	// ActivityTagBrokenByMove is an activity that a walk ends.
	ActivityTagBrokenByMove
	// ActivityTagBrokenBySkill is an activity that a skill or an attack ends.
	ActivityTagBrokenBySkill
	// ActivityTagDragonFlight is the charge of dragon flight.
	ActivityTagDragonFlight
	// ActivityTagSeclusion is a character in seclusion.
	ActivityTagSeclusion
	// ActivityTagBrokenByOtherAction is an activity that anything else that the character does
	// ends, besides a walk and a skill: using or picking up an item, changing what it wears, or
	// being hit.
	ActivityTagBrokenByOtherAction
)

// activityTagNames are the names of the tags, by the tag, as a review of the content shows them.
var activityTagNames = map[ActivityTag]string{
	ActivityTagMove: "move", ActivityTagSkill: "skill", ActivityTagRooted: "rooted",
	ActivityTagBusy: "busy", ActivityTagBrokenByMove: "broken_by_move",
	ActivityTagBrokenBySkill: "broken_by_skill", ActivityTagDragonFlight: "dragon_flight",
	ActivityTagSeclusion: "seclusion", ActivityTagBrokenByOtherAction: "broken_by_other_action",
}

// ActivityTag is one tag of a kind of activity. Tags are in the code, never in a state: each kind
// declares its own by hand (activity_table.go).
type ActivityTag uint8

// ActivityTags is a set of tags.
type ActivityTags uint64

// Has reports whether the set holds the tag.
func (tags ActivityTags) Has(tag ActivityTag) bool { return tags&(1<<tag) != 0 }

// Names are the names of the tags of the set, in the order of the tags.
func (tags ActivityTags) Names() []string {
	var names []string
	for tag := range ActivityTag(64) {
		if tags.Has(tag) {
			names = append(names, activityTagNames[tag])
		}
	}
	return names
}

// activityTagsOf is the set of the tags.
func activityTagsOf(tags ...ActivityTag) ActivityTags {
	var set ActivityTags
	for _, tag := range tags {
		set |= 1 << tag
	}
	return set
}

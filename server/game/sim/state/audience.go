package state

import "slices"

// The kinds of audience. A new kind is added at the end of the list, and a number is never changed
// or reused.
const (
	// EveryoneKind is everyone who watches the scope that the event came from: all the characters
	// of a zonelayer or of a zone, or every player for the world.
	EveryoneKind AudienceKind = iota + 1
	// CharactersKind is a list of characters, which may be one.
	CharactersKind
	// PlayersKind is a list of players, which may be one. It is for what is between players and not
	// between characters, which a character that has no player could not receive.
	PlayersKind
	// InSightOfKind is whoever sees a part of any of some areas of the map. How far an observer
	// sees is decided where the audience is resolved, not by the event.
	InSightOfKind
	// SightOwnersKind is a list of sight owners: each is a group whose characters share their
	// sight, or a character that sees by itself, and an event that goes to an owner goes to all
	// that see by it.
	SightOwnersKind
)

// AudienceKind says how an Audience names the ones who receive an event.
type AudienceKind uint8

// Audience says who receives an event. The event declares it, and whatever sends events to the
// clients resolves it: the events themselves never name a connection. An audience is meant for the
// ones that can observe the scope that emitted the event, and observers are characters (a character
// that has a player is shown to that player; an NPC may receive the same events to decide what to
// do).
//
// An audience is built with the functions below and never by filling the fields, because only the
// fields of its own kind mean anything.
type Audience struct {
	Kind       AudienceKind
	Characters []CharacterID // for CharactersKind
	Players    []PlayerID    // for PlayersKind
	Areas      []Rect        // for InSightOfKind
	Owners     []SightOwner  // for SightOwnersKind
}

// AudienceEveryone is everyone who watches the scope the event came from.
func AudienceEveryone() Audience { return Audience{Kind: EveryoneKind} }

// AudienceCharacters is the given characters, and only them.
func AudienceCharacters(ids ...CharacterID) Audience {
	return Audience{Kind: CharactersKind, Characters: ids}
}

// AudiencePlayers is the given players, and only them.
func AudiencePlayers(ids ...PlayerID) Audience {
	return Audience{Kind: PlayersKind, Players: ids}
}

// AudienceSightOwners is the given sight owners, and only them.
func AudienceSightOwners(owners ...SightOwner) Audience {
	return Audience{Kind: SightOwnersKind, Owners: owners}
}

// AudienceInSightOf is whoever sees a part of any of the areas: a viewer sees an area when a
// position of it is within its sight. An area is the footprint of an entity (FootprintOf), or a
// point as a rectangle of one position.
func AudienceInSightOf(areas ...Rect) Audience {
	return Audience{Kind: InSightOfKind, Areas: areas}
}

// Clone returns an audience that shares nothing with this one.
func (audience Audience) Clone() Audience {
	audience.Characters = slices.Clone(audience.Characters)
	audience.Players = slices.Clone(audience.Players)
	audience.Areas = slices.Clone(audience.Areas)
	audience.Owners = slices.Clone(audience.Owners)
	return audience
}

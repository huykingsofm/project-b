package deliverygame

import (
	"fmt"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

var (
	_ delivery.TagTracker              = (*Game)(nil)
	_ delivery.InterestMaker           = (*Game)(nil)
	_ delivery.EventRouter             = (*Game)(nil)
	_ delivery.EventEncoder            = (*Game)(nil)
	_ delivery.ViewBuilder[state.Tags] = (*Game)(nil)
)

// listening is a channel of an engine that a viewer listens to, and whether it is part of the state
// of the engine: what the state tells it holds what the channel's events change.
type listening struct {
	key          delivery.ChannelKey
	carriesState bool
}

// listeningByType says, for each type of state, what a viewer with the tags listens to in an
// engine of that type. A new type of state is a new entry.
var listeningByType = map[sim.StateType]func(tags state.Tags) []listening{
	// the world tells a viewer the items of its character, so that channel is part of the state
	state.WorldType: func(tags state.Tags) []listening { return listeningOf(tags, false, true) },
	// a zone and a zonelayer tell a viewer what everyone who is there sees, so that is the state
	state.ZoneType:      listenToWhatEveryoneSees,
	state.ZoneLayerType: listenToWhatEveryoneSees,
}

func listenToWhatEveryoneSees(tags state.Tags) []listening {
	return listeningOf(tags, true, false)
}

// listeningOf is the public channel, the channel of the character of the viewer and the channel of
// the person who plays it, each with whether it is part of the state of its engine (the one of the
// person is never).
func listeningOf(tags state.Tags, publicCarriesState, characterCarriesState bool) []listening {
	out := []listening{{key: publicChannelKey(), carriesState: publicCarriesState}}
	if id, ok := tags.Get(state.CharacterTag); ok {
		out = append(out, listening{
			key: characterChannelKey(state.CharacterID(id)), carriesState: characterCarriesState,
		})
	}
	if id, ok := tags.Get(state.PlayerTag); ok {
		out = append(out, listening{key: playerChannelKey(state.PlayerID(id))})
	}
	return out
}

// tagsOfClaimKind says, for each kind of claim, the tags of what is held: who it is, and for a
// character where it is. A new kind of claim is a new entry.
var tagsOfClaimKind = map[uint16]func(d *Directory, id uint64) []state.Tag{
	playerClaimKind: func(_ *Directory, id uint64) []state.Tag {
		return []state.Tag{{Kind: state.PlayerTag, ID: id}}
	},
	characterClaimKind: func(d *Directory, id uint64) []state.Tag {
		return append(
			[]state.Tag{{Kind: state.CharacterTag, ID: id}},
			d.TagsOf(state.CharacterID(id)).All()...,
		)
	},
}

// channelsOfAudience says, for each kind of audience, the channels of an engine that an event of
// that audience goes to. Whoever can see an area is everyone who listens to the engine, until the
// grid of the map is built. A new kind of audience is a new entry.
var channelsOfAudience = map[state.AudienceKind]func(a state.Audience) []delivery.ChannelKey{
	state.EveryoneKind: func(state.Audience) []delivery.ChannelKey {
		return []delivery.ChannelKey{publicChannelKey()}
	},
	state.InSightOfKind: func(state.Audience) []delivery.ChannelKey {
		return []delivery.ChannelKey{publicChannelKey()}
	},
	state.CharactersKind: func(a state.Audience) []delivery.ChannelKey {
		keys := make([]delivery.ChannelKey, 0, len(a.Characters))
		for _, id := range a.Characters {
			keys = append(keys, characterChannelKey(id))
		}
		return keys
	},
	state.PlayersKind: func(a state.Audience) []delivery.ChannelKey {
		keys := make([]delivery.ChannelKey, 0, len(a.Players))
		for _, id := range a.Players {
			keys = append(keys, playerChannelKey(id))
		}
		return keys
	},
}

// viewBuilderByType says, for each type of state, how a viewer's view of a published copy of it is
// made and written. A new type of state is a new entry.
var viewBuilderByType = map[sim.StateType]func(
	g *Game, from sim.StateID, published sim.State, tags state.Tags,
) ([]byte, error){
	state.ZoneLayerType: func(
		g *Game, from sim.StateID, published sim.State, tags state.Tags,
	) ([]byte, error) {
		layer, ok := published.(*zonelayer.State)
		if !ok {
			return nil, notOfItsType(from, published)
		}
		return g.encoder.EncodeZoneLayerView(from, layer.View(tags))
	},
	state.ZoneType: func(
		g *Game, from sim.StateID, published sim.State, tags state.Tags,
	) ([]byte, error) {
		z, ok := published.(*zone.State)
		if !ok {
			return nil, notOfItsType(from, published)
		}
		return g.encoder.EncodeZoneView(from, z.View(tags))
	},
	state.WorldType: func(
		g *Game, from sim.StateID, published sim.State, tags state.Tags,
	) ([]byte, error) {
		w, ok := published.(*world.State)
		if !ok {
			return nil, notOfItsType(from, published)
		}
		return g.encoder.EncodeWorldView(from, w.View(tags))
	},
}

// Game is every port of the delivery for this game: it keeps the directory of the characters
// by the events, says where an event goes and what a connection listens to, and makes the views.
// Its methods that the hub calls on its own goroutine are not for another goroutine to call.
type Game struct {
	worldID   sim.StateID
	directory *Directory
	encoder   Encoder
}

// NewGame makes the game of the world with the ID, with the directory that it keeps and the encoder
// that writes what it tells.
func NewGame(worldID sim.StateID, directory *Directory, encoder Encoder) *Game {
	return &Game{worldID: worldID, directory: directory, encoder: encoder}
}

// ApplyEvent takes the event into the directory, and returns the claims on the characters whose
// place changed.
func (g *Game) ApplyEvent(from sim.StateID, event sim.Event) []delivery.ClaimKey {
	var changed []delivery.ClaimKey
	for _, id := range g.directory.Apply(from, event) {
		changed = append(changed, CharacterClaim(id))
	}
	return changed
}

// Interest says what a connection that holds the claims listens to: in the world, in the zone and
// in the zonelayer that its character is in, the channel for everyone, the one of the character
// and the one of the person who plays it.
func (g *Game) Interest(claims []delivery.ClaimKey) []delivery.Interest {
	tags := g.tagsOf(claims)
	engines := []sim.StateID{g.worldID}
	for _, kind := range []state.TagKind{state.ZoneTag, state.ZoneLayerTag} {
		if id, ok := tags.Get(kind); ok {
			engines = append(engines, sim.StateID(id))
		}
	}
	var interests []delivery.Interest
	for _, engine := range engines {
		listeningOfEngine, ok := listeningByType[engine.Type()]
		if !ok {
			continue
		}
		for _, l := range listeningOfEngine(tags) {
			interests = append(interests, delivery.Interest{
				Channel:      delivery.Channel{Engine: engine, Key: l.key},
				CarriesState: l.carriesState,
			})
		}
	}
	return interests
}

// Resolve says which channels of the engine an event goes to, by the audience it declares. An event
// that declares none goes nowhere.
func (g *Game) Resolve(_ sim.StateID, event sim.Event) []delivery.ChannelKey {
	declared, ok := event.(interface{ Audience() state.Audience })
	if !ok {
		return nil
	}
	audience := declared.Audience()
	channels, ok := channelsOfAudience[audience.Kind]
	if !ok {
		return nil
	}
	return channels(audience)
}

// EncodeEvent writes the event.
func (g *Game) EncodeEvent(from sim.StateID, event sim.Event) []byte {
	return g.encoder.EncodeEvent(from, event)
}

// ViewerOf is the tags of what the claims hold, which the state is given to decide what the
// connection may see of it.
func (g *Game) ViewerOf(claims []delivery.ClaimKey) state.Tags { return g.tagsOf(claims) }

// BuildState writes what the viewer may see of a published copy of an engine.
func (g *Game) BuildState(
	from sim.StateID, published sim.State, viewer state.Tags,
) ([]byte, error) {
	build, ok := viewBuilderByType[from.Type()]
	if !ok {
		return nil, fmt.Errorf("deliverygame: no view for the engine %d of the type %d",
			from, from.Type())
	}
	return build(g, from, published, viewer)
}

// tagsOf is the tags of what the claims hold, in the order the claims are given: a character
// brings where it is, which the directory knows.
func (g *Game) tagsOf(claims []delivery.ClaimKey) state.Tags {
	var tags state.Tags
	for _, claim := range claims {
		if of, ok := tagsOfClaimKind[claim.Kind]; ok {
			for _, tag := range of(g.directory, claim.ID) {
				tags = tags.With(tag)
			}
		}
	}
	return tags
}

func notOfItsType(from sim.StateID, published sim.State) error {
	return fmt.Errorf(
		"deliverygame: the copy of the engine %d is a %T, not the state of its type",
		from, published,
	)
}

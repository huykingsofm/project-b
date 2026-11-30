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
	_ delivery.ClaimObserver           = (*Game)(nil)
	_ delivery.SubscriptionMaker       = (*Game)(nil)
	_ delivery.EventRouter             = (*Game)(nil)
	_ delivery.EventEncoder            = (*Game)(nil)
	_ delivery.ViewBuilder[state.Tags] = (*Game)(nil)
)

// publicChannelKeys is the list of the one channel for everyone. The hub only reads what Resolve
// gives, so an event for everyone does not make a list of its own.
var publicChannelKeys = []delivery.ChannelKey{publicChannelKey()}

// tagsOfClaimKind says, for each kind of claim, the tags of what is held: for a player, who it is,
// and the character it plays and where that is, when it plays one. A new kind of claim is a new
// entry.
var tagsOfClaimKind = map[uint16]func(d *CharacterDirectory, id uint64) []state.Tag{
	state.PlayerClaimKind: func(d *CharacterDirectory, id uint64) []state.Tag {
		return d.TagsOfPlayer(state.PlayerID(id))
	},
}

// channelKeysOfAudience says, for each kind of audience, the channels of an engine that an event of
// that audience goes to. Whoever can see an area is, in a zonelayer, whoever subscribes to a cell
// that the area touches; in an engine with no grid it is everyone who subscribes to it. A new kind
// of audience is a new entry.
var channelKeysOfAudience = map[state.AudienceKind]func(
	from sim.StateID, a state.Audience,
) []delivery.ChannelKey{
	state.EveryoneKind: func(sim.StateID, state.Audience) []delivery.ChannelKey {
		return publicChannelKeys
	},
	state.InSightOfKind: func(from sim.StateID, a state.Audience) []delivery.ChannelKey {
		if from.Type() != state.ZoneLayerType {
			return publicChannelKeys
		}
		return cellChannelKeys(zonelayer.CellsOfArea(a.Area))
	},
	state.InCellsKind: func(_ sim.StateID, a state.Audience) []delivery.ChannelKey {
		return cellChannelKeys(a.Cells)
	},
	state.CharactersKind: func(_ sim.StateID, a state.Audience) []delivery.ChannelKey {
		keys := make([]delivery.ChannelKey, 0, len(a.Characters))
		for _, id := range a.Characters {
			keys = append(keys, characterChannelKey(id))
		}
		return keys
	},
	state.PlayersKind: func(_ sim.StateID, a state.Audience) []delivery.ChannelKey {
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
			return nil, newWrongStateTypeError(from, published)
		}
		return g.encoder.EncodeZoneLayerView(from, layer.View(tags))
	},
	state.ZoneType: func(
		g *Game, from sim.StateID, published sim.State, tags state.Tags,
	) ([]byte, error) {
		z, ok := published.(*zone.State)
		if !ok {
			return nil, newWrongStateTypeError(from, published)
		}
		return g.encoder.EncodeZoneView(from, z.View(tags))
	},
	state.WorldType: func(
		g *Game, from sim.StateID, published sim.State, tags state.Tags,
	) ([]byte, error) {
		w, ok := published.(*world.State)
		if !ok {
			return nil, newWrongStateTypeError(from, published)
		}
		return g.encoder.EncodeWorldView(from, w.View(tags))
	},
}

// Game is every port of the delivery for this game: it keeps the directory of the characters
// by the events, says where an event goes and what a connection subscribes to, and makes the views.
// Its methods that the hub calls on its own goroutine are not for another goroutine to call.
type Game struct {
	worldID   sim.StateID
	directory *CharacterDirectory
	encoder   ClientEncoder
	remover   *GuestCharacterRemover
}

// NewGame makes the game of the world with the ID, with the directory that it keeps, the encoder
// that writes what it tells, and the remover of the characters that no connection holds.
func NewGame(
	worldID sim.StateID, directory *CharacterDirectory, encoder ClientEncoder,
	remover *GuestCharacterRemover,
) *Game {
	return &Game{worldID: worldID, directory: directory, encoder: encoder, remover: remover}
}

// ApplyEvent takes the event into the directory, and returns the claims on the players whose tags
// changed: the character they play, or where it is. The remover sees it after the directory does.
func (g *Game) ApplyEvent(from sim.StateID, event sim.Event) []delivery.ClaimKey {
	var changed []delivery.ClaimKey
	for _, id := range g.directory.ApplyEvent(from, event) {
		changed = append(changed, PlayerClaimKey(id))
	}
	g.remover.ApplyEventToPendingRemovals(from, event)
	return changed
}

// ApplyEngineRetirement makes the directory forget the engine, and returns the claims on the
// players whose character was there.
func (g *Game) ApplyEngineRetirement(engine sim.StateID) []delivery.ClaimKey {
	var changed []delivery.ClaimKey
	for _, id := range g.directory.ApplyEngineRetirement(engine) {
		changed = append(changed, PlayerClaimKey(id))
	}
	return changed
}

// ClaimsReleased asks for the removal of the character that a person played through the connection
// that let go of the claims.
func (g *Game) ClaimsReleased(claims []delivery.ClaimKey) {
	g.remover.RemoveCharactersOfReleasedClaims(claims)
}

// ChannelsOf says what a connection that holds the claims subscribes to: in the world, in the zone
// and in the zonelayer that the character of its player is in, the channel for everyone, the one
// of the character and the one of the person who plays it; and in the zonelayer, the channels of
// the cells that its sight reaches.
func (g *Game) ChannelsOf(claims []delivery.ClaimKey) []delivery.Channel {
	tags := g.tagsOfClaims(claims)
	engines := []sim.StateID{g.worldID}
	for _, kind := range []state.TagKind{state.ZoneTagKind, state.ZoneLayerTagKind} {
		if id, ok := tags.IDOfKind(kind); ok {
			engines = append(engines, sim.StateID(id))
		}
	}
	var channels []delivery.Channel
	for _, engine := range engines {
		for _, key := range channelKeysOfTags(tags) {
			channels = append(channels, delivery.Channel{Engine: engine, Key: key})
		}
		if engine.Type() == state.ZoneLayerType {
			for _, key := range sightChannelKeys(tags) {
				channels = append(channels, delivery.Channel{Engine: engine, Key: key})
			}
		}
	}
	return channels
}

// Resolve says which channels of the engine an event goes to, by the audience it declares. An event
// that declares none goes nowhere.
func (g *Game) Resolve(from sim.StateID, event sim.Event) []delivery.ChannelKey {
	declared, ok := event.(interface{ Audience() state.Audience })
	if !ok {
		return nil
	}
	audience := declared.Audience()
	channels, ok := channelKeysOfAudience[audience.Kind]
	if !ok {
		return nil
	}
	return channels(from, audience)
}

// EncodeEvent writes the event.
func (g *Game) EncodeEvent(from sim.StateID, number uint32, event sim.Event) []byte {
	return g.encoder.EncodeEvent(from, number, event)
}

// ViewerOf is the tags of what the claims hold, which the state is given to decide what the
// connection may see of it.
func (g *Game) ViewerOf(claims []delivery.ClaimKey) state.Tags { return g.tagsOfClaims(claims) }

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

// tagsOfClaims is the tags of what the claims hold, in the order the claims are given: a player
// brings the character it plays and where it is, which the directory knows.
func (g *Game) tagsOfClaims(claims []delivery.ClaimKey) state.Tags {
	var tags state.Tags
	for _, claim := range claims {
		if of, ok := tagsOfClaimKind[claim.Kind]; ok {
			for _, tag := range of(g.directory, claim.ID) {
				tags = tags.WithTag(tag)
			}
		}
	}
	return tags
}

func newWrongStateTypeError(from sim.StateID, published sim.State) error {
	return fmt.Errorf(
		"deliverygame: the copy of the engine %d is a %T, not the state of its type",
		from, published,
	)
}

// channelKeysOfTags is what a viewer with the tags subscribes to in an engine: the channel for
// everyone, the channel of its character and the channel of the person who plays it.
func channelKeysOfTags(tags state.Tags) []delivery.ChannelKey {
	keys := []delivery.ChannelKey{publicChannelKey()}
	if id, ok := tags.IDOfKind(state.CharacterTagKind); ok {
		keys = append(keys, characterChannelKey(state.CharacterID(id)))
	}
	if id, ok := tags.IDOfKind(state.PlayerTagKind); ok {
		keys = append(keys, playerChannelKey(state.PlayerID(id)))
	}
	return keys
}

// sightChannelKeys is the channels of the cells that a viewer with the tags subscribes to in its
// zonelayer: the cells that its sight reaches from the cell that its subscription is centred on. A
// viewer with no cell subscribes to none.
func sightChannelKeys(tags state.Tags) []delivery.ChannelKey {
	packed, ok := tags.IDOfKind(state.CellTagKind)
	if !ok {
		return nil
	}
	sight, _ := tags.IDOfKind(state.SightTagKind)
	area := zonelayer.SightArea(state.UnpackCellRef(packed), int32(sight))
	return cellChannelKeys(zonelayer.CellsOfArea(area))
}

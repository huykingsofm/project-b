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
	_ delivery.TagTracker              = (*Ports)(nil)
	_ delivery.SubscriptionMaker       = (*Ports)(nil)
	_ delivery.EventRouter             = (*Ports)(nil)
	_ delivery.EventEncoder            = (*Ports)(nil)
	_ delivery.ViewBuilder[state.Tags] = (*Ports)(nil)
)

// publicChannelKeys is the list of the one channel for everyone. The hub only reads what Resolve
// gives, so an event for everyone does not make a list of its own.
var publicChannelKeys = []delivery.ChannelKey{publicChannelKey()}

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
// that audience goes to. Whoever can see an area is everyone who subscribes to the engine, until
// the grid of the map is built. A new kind of audience is a new entry.
var channelsOfAudience = map[state.AudienceKind]func(a state.Audience) []delivery.ChannelKey{
	state.EveryoneKind:  func(state.Audience) []delivery.ChannelKey { return publicChannelKeys },
	state.InSightOfKind: func(state.Audience) []delivery.ChannelKey { return publicChannelKeys },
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
	p *Ports, from sim.StateID, published sim.State, tags state.Tags,
) ([]byte, error){
	state.ZoneLayerType: func(
		p *Ports, from sim.StateID, published sim.State, tags state.Tags,
	) ([]byte, error) {
		layer, ok := published.(*zonelayer.State)
		if !ok {
			return nil, notOfItsType(from, published)
		}
		return p.encoder.EncodeZoneLayerView(from, layer.View(tags))
	},
	state.ZoneType: func(
		p *Ports, from sim.StateID, published sim.State, tags state.Tags,
	) ([]byte, error) {
		z, ok := published.(*zone.State)
		if !ok {
			return nil, notOfItsType(from, published)
		}
		return p.encoder.EncodeZoneView(from, z.View(tags))
	},
	state.WorldType: func(
		p *Ports, from sim.StateID, published sim.State, tags state.Tags,
	) ([]byte, error) {
		w, ok := published.(*world.State)
		if !ok {
			return nil, notOfItsType(from, published)
		}
		return p.encoder.EncodeWorldView(from, w.View(tags))
	},
}

// Ports is every port of the delivery for this game: it keeps the directory of the characters
// by the events, says where an event goes and what a connection subscribes to, and makes the views.
// Its methods that the hub calls on its own goroutine are not for another goroutine to call.
type Ports struct {
	worldID   sim.StateID
	directory *Directory
	encoder   ClientEncoder
}

// NewPorts makes the game of the world with the ID, with the directory that it keeps and the
// encoder that writes what it tells.
func NewPorts(worldID sim.StateID, directory *Directory, encoder ClientEncoder) *Ports {
	return &Ports{worldID: worldID, directory: directory, encoder: encoder}
}

// ApplyEvent takes the event into the directory, and returns the claims on the characters whose
// place changed.
func (p *Ports) ApplyEvent(from sim.StateID, event sim.Event) []delivery.ClaimKey {
	var changed []delivery.ClaimKey
	for _, id := range p.directory.Apply(from, event) {
		changed = append(changed, CharacterClaim(id))
	}
	return changed
}

// EngineRetired makes the directory forget the engine, and returns the claims on the characters
// that were there.
func (p *Ports) EngineRetired(engine sim.StateID) []delivery.ClaimKey {
	var changed []delivery.ClaimKey
	for _, id := range p.directory.EngineRetired(engine) {
		changed = append(changed, CharacterClaim(id))
	}
	return changed
}

// ChannelsOf says what a connection that holds the claims subscribes to: in the world, in the zone
// and in the zonelayer that its character is in, the channel for everyone, the one of the character
// and the one of the person who plays it.
func (p *Ports) ChannelsOf(claims []delivery.ClaimKey) []delivery.Channel {
	tags := p.tagsOf(claims)
	engines := []sim.StateID{p.worldID}
	for _, kind := range []state.TagKind{state.ZoneTag, state.ZoneLayerTag} {
		if id, ok := tags.Get(kind); ok {
			engines = append(engines, sim.StateID(id))
		}
	}
	var channels []delivery.Channel
	for _, engine := range engines {
		for _, key := range channelKeysOf(tags) {
			channels = append(channels, delivery.Channel{Engine: engine, Key: key})
		}
	}
	return channels
}

// Resolve says which channels of the engine an event goes to, by the audience it declares. An event
// that declares none goes nowhere.
func (p *Ports) Resolve(_ sim.StateID, event sim.Event) []delivery.ChannelKey {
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
func (p *Ports) EncodeEvent(from sim.StateID, number uint32, event sim.Event) []byte {
	return p.encoder.EncodeEvent(from, number, event)
}

// ViewerOf is the tags of what the claims hold, which the state is given to decide what the
// connection may see of it.
func (p *Ports) ViewerOf(claims []delivery.ClaimKey) state.Tags { return p.tagsOf(claims) }

// BuildState writes what the viewer may see of a published copy of an engine.
func (p *Ports) BuildState(
	from sim.StateID, published sim.State, viewer state.Tags,
) ([]byte, error) {
	build, ok := viewBuilderByType[from.Type()]
	if !ok {
		return nil, fmt.Errorf("deliverygame: no view for the engine %d of the type %d",
			from, from.Type())
	}
	return build(p, from, published, viewer)
}

// tagsOf is the tags of what the claims hold, in the order the claims are given: a character
// brings where it is, which the directory knows.
func (p *Ports) tagsOf(claims []delivery.ClaimKey) state.Tags {
	var tags state.Tags
	for _, claim := range claims {
		if of, ok := tagsOfClaimKind[claim.Kind]; ok {
			for _, tag := range of(p.directory, claim.ID) {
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

// channelKeysOf is what a viewer with the tags subscribes to in an engine: the channel for
// everyone, the channel of its character and the channel of the person who plays it.
func channelKeysOf(tags state.Tags) []delivery.ChannelKey {
	keys := []delivery.ChannelKey{publicChannelKey()}
	if id, ok := tags.Get(state.CharacterTag); ok {
		keys = append(keys, characterChannelKey(state.CharacterID(id)))
	}
	if id, ok := tags.Get(state.PlayerTag); ok {
		keys = append(keys, playerChannelKey(state.PlayerID(id)))
	}
	return keys
}

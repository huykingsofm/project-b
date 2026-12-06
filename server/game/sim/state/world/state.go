// Package world holds the state of the world: the private messages between players, the character
// that each player plays, and the groups. It follows the same rules as the
// state of a zonelayer: data and nothing else, changed only through its own methods, with events
// of its own.
package world

import (
	"slices"
	"time"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/world/event"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/logging"
	"github.com/huykingsofm/project-b/shared/ring"
	"github.com/huykingsofm/project-b/shared/stablebimap"
	"github.com/huykingsofm/project-b/shared/stablemap"
)

// chatKeep is how many private messages the world keeps.
const chatKeep = 1000

// The tags that the world gives its requests for engines, which the cluster gives back with the
// answer: what the engine that was made is.
const (
	TagZone   byte = iota + 1 // the engine is a zone of the world
	TagHidden                 // the engine is the hidden engine of the world
)

// PrivateChatMessage is something a player sent privately to another player. A private message is
// between players, not between characters: a character is not always played by a player.
type PrivateChatMessage struct {
	fromID state.PlayerID
	toID   state.PlayerID
	text   string
	tick   uint64
}

// NewPrivateChatMessage makes a private message that a player said to another at a tick.
func NewPrivateChatMessage(
	fromID, toID state.PlayerID, text string, tick uint64,
) PrivateChatMessage {
	return PrivateChatMessage{
		fromID: fromID, toID: toID,
		text: text, tick: tick,
	}
}

// State is the state of the world.
type State struct {
	// Data.
	tick uint64
	// tickMs is how long a tick of the engine is, in milliseconds (0: not told)
	tickMs uint32
	// clock is the real time of a tick, which what is outside the game sets
	clock state.Clock
	// zones and ZoneLayers are every zone and every zonelayer of the world, in the order they were
	// added: the world is where an engine learns which other engines there are.
	zones []sim.StateID
	// hiddenID is the hidden engine, which holds the characters that no connection holds (0: none
	// yet)
	hiddenID    sim.StateID
	privateChat ring.Ring[PrivateChatMessage]

	// lastCharacterID is the highest ID of a character that the world gave to a player: the next
	// is one above, and an ID is never given twice.
	// characters says who plays whom, one character for a player and one player for a character,
	// and characterNames is the name that each of them was given.
	lastCharacterID state.CharacterID
	characters      stablebimap.BiMap[state.PlayerID, state.CharacterID]
	characterNames  stablemap.Map[state.CharacterID, string]

	// groups is the groups that a character joined: the world keeps them (R12), and a character
	// carries the one it is in when it enters a zonelayer
	groups stablemap.Map[state.GroupID, state.Group]

	// Events: not data, never cloned.
	events sim.Events[sim.Event]
}

// NewState makes the state of an empty world.
func NewState() *State {
	return &State{privateChat: ring.New[PrivateChatMessage](chatKeep)}
}

// AdvanceTick takes the state to the next tick.
func (worldState *State) AdvanceTick() { worldState.tick++ }

// Type is the type of the state of a world.
func (worldState *State) Type() sim.StateType { return state.WorldType }

// Tick is the tick that the state is at.
func (worldState *State) Tick() uint64 { return worldState.tick }

// TickPeriod is how long a tick of the engine of this state is, or 0 when the state was given none
// and its engine ticks at the period of the cluster.
func (worldState *State) TickPeriod() time.Duration { return state.PeriodOf(worldState.tickMs) }

// TickMs is the length of a tick in milliseconds: 0 when the state was given none.
func (worldState *State) TickMs() uint32 { return worldState.tickMs }

// WithTickMs gives the state the length of a tick of its engine, in milliseconds, and returns it.
func (worldState *State) WithTickMs(milliseconds uint32) *State {
	worldState.tickMs = milliseconds
	return worldState
}

// SyncClock sets the clock of the state: now, at its tick, it is unixMs milliseconds since 1970.
func (worldState *State) SyncClock(unixMs uint64) {
	worldState.clock = state.Clock{UnixMs: unixMs, Tick: worldState.tick}
}

// WithClock gives the state a clock, and returns it: what an engine is made with, from the clock
// of the engine that asked for it.
func (worldState *State) WithClock(clock state.Clock) *State {
	worldState.clock = clock
	return worldState
}

// UnixMsAt is the real time of a tick of the state, in milliseconds since 1970, by its clock: 0
// when it was never set.
func (worldState *State) UnixMsAt(tick uint64) uint64 {
	return worldState.clock.UnixMsAt(tick, worldState.tickMs)
}

// Clone returns a copy of the data that shares nothing with the state, and has no event: what the
// engine publishes for the other engines to read.
func (worldState *State) Clone() sim.State { return worldState.clone() }

// TakeEvents returns the events of the tick and empties them.
func (worldState *State) TakeEvents() []sim.Event { return worldState.events.Take() }

// ZoneIDs returns every zone of the world, in the order they were added. The slice is a view: do
// not change it.
func (worldState *State) ZoneIDs() []sim.StateID { return worldState.zones }

// HiddenID returns the hidden engine of the world, and 0 when it has none yet.
func (worldState *State) HiddenID() sim.StateID { return worldState.hiddenID }

// AddZone makes the world know a zone. A zone it knows already is not added again.
func (worldState *State) AddZone(zoneID sim.StateID) {
	if !slices.Contains(worldState.zones, zoneID) {
		worldState.zones = append(worldState.zones, zoneID)
	}
}

// SendPrivateMessage records a private message between two players and tells the clients.
func (worldState *State) SendPrivateMessage(privateChatMessage PrivateChatMessage) {
	worldState.privateChat.Add(privateChatMessage)
	worldState.events.Add(
		event.PrivateChatMessageSent{
			FromID: privateChatMessage.fromID, ToID: privateChatMessage.toID,
			Text:         privateChatMessage.text,
			SentAtUnixMs: worldState.UnixMsAt(privateChatMessage.tick),
		},
	)
}

// CreateCharacterOfPlayer gives the player a new character with the name, one above the last ID
// that was given, and tells the player (PlayerCharacterCreated). A player that has a character gets
// no second one: it returns the one it has, and false.
func (worldState *State) CreateCharacterOfPlayer(
	playerID state.PlayerID, name string,
) (characterID state.CharacterID, isNew bool) {
	if characterID, ok := worldState.characters.GetByV1(playerID); ok {
		return characterID, false
	}
	worldState.lastCharacterID++
	characterID = worldState.lastCharacterID
	worldState.characters.Link(playerID, characterID)
	worldState.characterNames.Set(characterID, name)
	worldState.events.Add(
		event.PlayerCharacterCreated{PlayerID: playerID, CharacterID: characterID, Name: name},
	)
	return characterID, true
}

// AddGroupIfMissing gives the group with the ID that the world keeps, and makes it when it has
// none: a group shares its sight at first. It returns no group for ID 0, which is no group.
func (worldState *State) AddGroupIfMissing(id state.GroupID) state.Group {
	if id == 0 {
		return state.Group{}
	}
	if group, ok := worldState.groups.Get(id); ok {
		return group
	}
	group := state.Group{ID: id, ShareSight: true}
	worldState.groups.Set(id, group)
	return group
}

// NewCharacterID gives the ID of a character that no player plays, a monster, which the world
// makes: one above the last that was given, never given twice.
func (worldState *State) NewCharacterID() state.CharacterID {
	worldState.lastCharacterID++
	return worldState.lastCharacterID
}

// RegisterGroup makes a group that the world keeps, with the ID one above the largest that it keeps
// (1 when it keeps none), and returns it: a group shares its sight at first.
func (worldState *State) RegisterGroup() state.Group {
	var largest state.GroupID
	for _, group := range worldState.groups.All() {
		largest = max(largest, group.ID)
	}
	group := state.Group{ID: largest + 1, ShareSight: true}
	worldState.groups.Set(group.ID, group)
	return group
}

// ForgetCharacter forgets a character that left the world for good: the player that played it,
// which is told. It does nothing for a character that the world does not know.
func (worldState *State) ForgetCharacter(characterID state.CharacterID) {
	playerID, ok := worldState.characters.GetByV2(characterID)
	if !ok {
		return
	}
	worldState.characters.UnlinkByV2(characterID)
	worldState.characterNames.Delete(characterID)
	worldState.events.Add(event.PlayerLeft{PlayerID: playerID, CharacterID: characterID})
}

// CharacterOfPlayer is the character that the player plays in the world, when it has one.
func (worldState *State) CharacterOfPlayer(playerID state.PlayerID) (state.CharacterID, bool) {
	return worldState.characters.GetByV1(playerID)
}

// PlayerIDs returns the players that have a character in the world, in the order they joined,
// except that the one that joined last takes the place of one that left. The slice is made for the
// caller.
func (worldState *State) PlayerIDs() []state.PlayerID {
	players := make([]state.PlayerID, 0, worldState.characters.Len())
	for playerID := range worldState.characters.AllV1() {
		players = append(players, playerID)
	}
	return players
}

// PlayerOfCharacter is the player that plays the character, when a player does.
func (worldState *State) PlayerOfCharacter(characterID state.CharacterID) (state.PlayerID, bool) {
	return worldState.characters.GetByV2(characterID)
}

// PrivateMessageCount is how many private messages the world keeps.
func (worldState *State) PrivateMessageCount() int { return worldState.privateChat.Len() }

// View returns what a viewer with the tags may see of the world: the character that the player of
// the tags plays.
func (worldState *State) View(tags state.Tags) WorldView {
	player, ok := tags.IDOfKind(state.PlayerTagKind)
	if !ok {
		return WorldView{}
	}
	characterID, _ := worldState.CharacterOfPlayer(state.PlayerID(player))
	return WorldView{OwnCharacterID: characterID}
}

// Encode writes the data of the state: its tick, the zones and zonelayers it knows, the private
// messages, and the last ID of a character that it gave with
// the character of each player. The events are not data (R9) and are not written.
func (worldState *State) Encode(writer *binary.Writer) error {
	writer.Uvarint(worldState.tick)
	writer.Uvarint(uint64(worldState.tickMs))
	worldState.clock.Encode(writer)
	writer.Uvarint(uint64(len(worldState.zones)))
	for _, id := range worldState.zones {
		writer.Uvarint(uint64(id))
	}
	writer.Uvarint(uint64(worldState.hiddenID))
	rows := worldState.privateChat.Rows()
	writer.Uvarint(uint64(len(rows)))
	for _, row := range rows {
		writer.Uvarint(uint64(row.fromID))
		writer.Uvarint(uint64(row.toID))
		writer.String(row.text)
		writer.Uvarint(row.tick)
	}
	writer.Uvarint(uint64(worldState.lastCharacterID))
	writer.Uvarint(uint64(worldState.characters.Len()))
	for playerID, characterID := range worldState.characters.AllV1() {
		name, _ := worldState.characterNames.Get(characterID)
		writer.Uvarint(uint64(playerID))
		writer.Uvarint(uint64(characterID))
		writer.String(name)
	}
	writer.Uvarint(uint64(worldState.groups.Len()))
	for _, group := range worldState.groups.All() {
		group.Encode(writer)
	}
	return nil
}

// Hash returns a number that depends on the data of the state and on nothing else.
func (worldState *State) Hash() uint64 {
	hasher := sim.NewHasher()
	hasher.U64(worldState.tick)
	hasher.U64(uint64(worldState.tickMs))
	worldState.clock.Hash(&hasher)
	for _, id := range worldState.zones {
		hasher.U64(uint64(id))
	}
	hasher.U64(uint64(worldState.hiddenID))
	hasher.U64(uint64(worldState.privateChat.Len()))
	hasher.U64(uint64(worldState.lastCharacterID))
	for playerID, characterID := range worldState.characters.AllV1() {
		hasher.U64(uint64(playerID))
		hasher.U64(uint64(characterID))
	}
	for _, group := range worldState.groups.All() {
		hasher.U64(uint64(group.ID))
		hasher.Bool(group.ShareSight)
	}
	return hasher.Sum()
}

// HandleDirective takes the answer of the cluster to a request of the world for an engine: the
// zone or the zonelayer that was made is listed by the world, which is the one that knows which
// zones and zonelayers there are (R12). An engine that could not be made is not listed.
func (worldState *State) HandleDirective(
	_ *sim.Context, _ *sim.ActionRegistry[*State], directiveResponse sim.DirectiveResponse,
) {
	if directiveResponse.Kind != sim.DirectiveCreateEngine || len(directiveResponse.Tag) == 0 {
		return
	}
	if directiveResponse.Failure != "" {
		logging.Warn(
			"the world asked for an engine that was not made", "failure", directiveResponse.Failure,
		)
		return
	}
	switch directiveResponse.Tag[0] {
	case TagZone:
		worldState.AddZone(directiveResponse.Engine)
	case TagHidden:
		worldState.hiddenID = directiveResponse.Engine
	}
}

// clone returns a copy of the data, with an empty event.
func (worldState *State) clone() *State {
	return &State{
		tick:        worldState.tick,
		tickMs:      worldState.tickMs,
		clock:       worldState.clock,
		zones:       slices.Clone(worldState.zones),
		hiddenID:    worldState.hiddenID,
		privateChat: worldState.privateChat.Clone(),

		lastCharacterID: worldState.lastCharacterID,
		characters:      worldState.characters.Clone(),
		characterNames:  worldState.characterNames.Clone(),
		groups:          worldState.groups.Clone(),
	}
}

var _ ReadOnlyWorldState = (*State)(nil)

var _ sim.DirectiveHandler[*State] = (*State)(nil)

// ReadOnlyWorldState is the read methods of the state of the world: what an action may use of a
// copy that another engine published, which it must never change (R5, R12).
type ReadOnlyWorldState interface {
	Hash() uint64
	ZoneIDs() []sim.StateID
	HiddenID() sim.StateID
}

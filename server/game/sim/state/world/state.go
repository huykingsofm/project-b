// Package world holds the state of the world: the private messages between players, the items of
// the characters, and the character that each player plays. It follows the same rules as the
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
	TagZone      byte = iota + 1 // the engine is a zone of the world
	TagZoneLayer                 // the engine is a zonelayer of a zone of the world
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
	// zones and ZoneLayers are every zone and every zonelayer of the world, in the order they were
	// added: the world is where an engine learns which other engines there are.
	zones       []sim.StateID
	zoneLayers  []sim.StateID
	privateChat ring.Ring[PrivateChatMessage]

	// inventories holds the slots of every character: the items of a character belong to the world
	// (R12).
	inventories stablemap.Map[state.CharacterID, Inventory]

	// lastCharacterID is the highest ID of a character that the world gave to a player: the next
	// is one above, and an ID is never given twice, since the items of a character are kept by it.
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
func (s *State) AdvanceTick() { s.tick++ }

// Type is the type of the state of a world.
func (s *State) Type() sim.StateType { return state.WorldType }

// Tick is the tick that the state is at.
func (s *State) Tick() uint64 { return s.tick }

// TickPeriod is how long a tick of the engine of this state is, or 0 when the state was given none
// and its engine ticks at the period of the cluster.
func (s *State) TickPeriod() time.Duration { return state.PeriodOf(s.tickMs) }

// TickMs is the length of a tick in milliseconds: 0 when the state was given none.
func (s *State) TickMs() uint32 { return s.tickMs }

// WithTickMs gives the state the length of a tick of its engine, in milliseconds, and returns it.
func (s *State) WithTickMs(ms uint32) *State {
	s.tickMs = ms
	return s
}

// Clone returns a copy of the data that shares nothing with the state, and has no event: what the
// engine publishes for the other engines to read.
func (s *State) Clone() sim.State { return s.clone() }

// TakeEvents returns the events of the tick and empties them.
func (s *State) TakeEvents() []sim.Event { return s.events.Take() }

// ZoneIDs returns every zone of the world, in the order they were added. The slice is a view: do
// not change it.
func (s *State) ZoneIDs() []sim.StateID { return s.zones }

// ZoneLayerIDs returns every zonelayer of the world, in the order they were added. The slice is a
// view: do not change it.
func (s *State) ZoneLayerIDs() []sim.StateID { return s.zoneLayers }

// AddZone makes the world know a zone. A zone it knows already is not added again.
func (s *State) AddZone(zoneID sim.StateID) {
	if !slices.Contains(s.zones, zoneID) {
		s.zones = append(s.zones, zoneID)
	}
}

// AddZoneLayer makes the world know a zonelayer, which the cluster gave an ID. It reports false for
// an ID that is not one of a zonelayer, and for one that the world knows already.
func (s *State) AddZoneLayer(zoneLayerID sim.StateID) bool {
	if zoneLayerID.Type() != state.ZoneLayerType || zoneLayerID.Local() == 0 ||
		slices.Contains(s.zoneLayers, zoneLayerID) {
		return false
	}
	s.zoneLayers = append(s.zoneLayers, zoneLayerID)
	return true
}

// RemoveZoneLayer makes the world forget a zonelayer. The ID is not given again. It reports false
// for an ID that is not one of a zonelayer of the world.
func (s *State) RemoveZoneLayer(zoneLayerID sim.StateID) bool {
	if zoneLayerID.Type() != state.ZoneLayerType || !slices.Contains(s.zoneLayers, zoneLayerID) {
		return false
	}
	s.zoneLayers = slices.DeleteFunc(
		s.zoneLayers, func(id sim.StateID) bool { return id == zoneLayerID },
	)
	return true
}

// SendPrivateMessage records a private message between two players and tells the clients.
func (s *State) SendPrivateMessage(m PrivateChatMessage) {
	s.privateChat.Add(m)
	s.events.Add(
		event.PrivateChatMessageSent{FromID: m.fromID, ToID: m.toID, Text: m.text, Tick: m.tick},
	)
}

// AddItemToCharacter puts count items of a kind in the inventory of a character and returns how
// many did not fit. The inventory has slotLimit slots (made when it is first needed, and made
// longer, never shorter, when the limit grows), and a slot holds at most stackLimit items of one
// kind. The items fill the slots that already hold that kind first, and then the empty slots, in
// order. The events tell the clients how many were added.
func (s *State) AddItemToCharacter(
	characterID state.CharacterID,
	itemID state.ItemID,
	count uint32,
	inventorySlotLimit int,
	stackLimit uint32,
) uint32 {
	inventory, _ := s.inventories.Get(characterID)
	inventory = inventory.Clone()
	for len(inventory.slots) < inventorySlotLimit {
		inventory.slots = append(inventory.slots, InventorySlot{})
	}
	left := topUpInventorySlotsOfKind(inventory.slots, itemID, count, stackLimit)
	left = fillEmptyInventorySlots(inventory.slots, itemID, left, stackLimit)
	s.inventories.Set(characterID, inventory)
	if added := count - left; added > 0 {
		s.events.Add(
			event.CharacterItemAdded{CharacterID: characterID, ItemID: itemID, Count: added},
		)
	}
	return left
}

// JoinPlayer gives the player a character with the name, and tells the clients: a new ID, one above
// the last that was given, when the player has none, and the one it has when it has. It returns
// the ID, and whether it is a new one: the character is made only for a new one.
func (s *State) JoinPlayer(
	playerID state.PlayerID, name string,
) (characterID state.CharacterID, isNew bool) {
	if characterID, ok := s.characters.GetByV1(playerID); ok {
		known, _ := s.characterNames.Get(characterID)
		s.events.Add(event.PlayerJoined{PlayerID: playerID, CharacterID: characterID, Name: known})
		return characterID, false
	}
	s.lastCharacterID++
	characterID = s.lastCharacterID
	s.characters.Link(playerID, characterID)
	s.characterNames.Set(characterID, name)
	s.events.Add(event.PlayerJoined{PlayerID: playerID, CharacterID: characterID, Name: name})
	return characterID, true
}

// AddGroupIfMissing gives the group with the ID that the world keeps, and makes it when it has
// none: a group shares its sight at first. It returns no group for ID 0, which is no group.
func (s *State) AddGroupIfMissing(id state.GroupID) state.Group {
	if id == 0 {
		return state.Group{}
	}
	if group, ok := s.groups.Get(id); ok {
		return group
	}
	group := state.Group{ID: id, ShareSight: true}
	s.groups.Set(id, group)
	return group
}

// NewCharacterID gives the ID of a character that no player plays, a monster, which the world
// makes: one above the last that was given, never given twice.
func (s *State) NewCharacterID() state.CharacterID {
	s.lastCharacterID++
	return s.lastCharacterID
}

// RegisterGroup makes a group that the world keeps, with the ID one above the largest that it keeps
// (1 when it keeps none), and returns it: a group shares its sight at first.
func (s *State) RegisterGroup() state.Group {
	var largest state.GroupID
	for _, group := range s.groups.All() {
		largest = max(largest, group.ID)
	}
	group := state.Group{ID: largest + 1, ShareSight: true}
	s.groups.Set(group.ID, group)
	return group
}

// ForgetCharacter forgets a character that left the world for good: the inventory with the items
// in it, and the player that played it, which is told. It does nothing for a character that the
// world does not know.
func (s *State) ForgetCharacter(characterID state.CharacterID) {
	s.inventories.Delete(characterID)
	playerID, ok := s.characters.GetByV2(characterID)
	if !ok {
		return
	}
	s.characters.UnlinkByV2(characterID)
	s.characterNames.Delete(characterID)
	s.events.Add(event.PlayerLeft{PlayerID: playerID, CharacterID: characterID})
}

// CharacterOfPlayer is the character that the player plays in the world, when it has one.
func (s *State) CharacterOfPlayer(playerID state.PlayerID) (state.CharacterID, bool) {
	return s.characters.GetByV1(playerID)
}

// PlayerIDs returns the players that have a character in the world, in the order they joined,
// except that the one that joined last takes the place of one that left. The slice is made for the
// caller.
func (s *State) PlayerIDs() []state.PlayerID {
	players := make([]state.PlayerID, 0, s.characters.Len())
	for playerID := range s.characters.AllV1() {
		players = append(players, playerID)
	}
	return players
}

// PlayerOfCharacter is the player that plays the character, when a player does.
func (s *State) PlayerOfCharacter(characterID state.CharacterID) (state.PlayerID, bool) {
	return s.characters.GetByV2(characterID)
}

// PrivateMessageCount is how many private messages the world keeps.
func (s *State) PrivateMessageCount() int { return s.privateChat.Len() }

// ItemsHeld is how many items of a kind a character holds, in all the slots of its inventory.
func (s *State) ItemsHeld(characterID state.CharacterID, itemID state.ItemID) uint32 {
	inventory, _ := s.inventories.Get(characterID)
	var total uint32
	for _, slot := range inventory.slots {
		if slot.count > 0 && slot.itemID == itemID {
			total += slot.count
		}
	}
	return total
}

// InventorySlots returns the slots of the inventory of a character, in order, empty ones included.
func (s *State) InventorySlots(characterID state.CharacterID) []InventorySlot {
	inventory, _ := s.inventories.Get(characterID)
	return slices.Clone(inventory.slots)
}

// View returns what a viewer with the tags may see of the world: the items of the character that
// the tags name, and nothing of another character.
func (s *State) View(tags state.Tags) WorldView {
	var view WorldView
	id, ok := tags.IDOfKind(state.CharacterTagKind)
	if !ok {
		return view
	}
	for _, slot := range s.InventorySlots(state.CharacterID(id)) {
		if slot.Count() > 0 {
			view.Items = append(
				view.Items, ItemStackView{ItemID: slot.ItemID(), Count: slot.Count()},
			)
		}
	}
	return view
}

// Encode writes the data of the state: its tick, the zones and zonelayers it knows, the private
// messages, the inventory of every character, and the last ID of a character that it gave with
// the character of each player. The events are not data (R9) and are not written.
func (s *State) Encode(w *binary.Writer) error {
	w.Uvarint(s.tick)
	w.Uvarint(uint64(s.tickMs))
	w.Uvarint(uint64(len(s.zones)))
	for _, id := range s.zones {
		w.Uvarint(uint64(id))
	}
	w.Uvarint(uint64(len(s.zoneLayers)))
	for _, id := range s.zoneLayers {
		w.Uvarint(uint64(id))
	}
	rows := s.privateChat.Rows()
	w.Uvarint(uint64(len(rows)))
	for _, m := range rows {
		w.Uvarint(uint64(m.fromID))
		w.Uvarint(uint64(m.toID))
		w.String(m.text)
		w.Uvarint(m.tick)
	}
	w.Uvarint(uint64(s.inventories.Len()))
	for characterID, inventory := range s.inventories.All() {
		w.Uvarint(uint64(characterID))
		w.Uvarint(uint64(len(inventory.slots)))
		for _, slot := range inventory.slots {
			w.Uvarint(uint64(slot.itemID))
			w.Uvarint(uint64(slot.count))
		}
	}
	w.Uvarint(uint64(s.lastCharacterID))
	w.Uvarint(uint64(s.characters.Len()))
	for playerID, characterID := range s.characters.AllV1() {
		name, _ := s.characterNames.Get(characterID)
		w.Uvarint(uint64(playerID))
		w.Uvarint(uint64(characterID))
		w.String(name)
	}
	w.Uvarint(uint64(s.groups.Len()))
	for _, group := range s.groups.All() {
		group.Encode(w)
	}
	return nil
}

// Hash returns a number that depends on the data of the state and on nothing else.
func (s *State) Hash() uint64 {
	h := sim.NewHasher()
	h.U64(s.tick)
	h.U64(uint64(s.tickMs))
	for _, id := range s.zones {
		h.U64(uint64(id))
	}
	for _, id := range s.zoneLayers {
		h.U64(uint64(id))
	}
	h.U64(uint64(s.privateChat.Len()))
	for characterID, inventory := range s.inventories.All() {
		h.U64(uint64(characterID))
		for _, inventorySlot := range inventory.slots {
			h.U64(uint64(inventorySlot.itemID))
			h.U64(uint64(inventorySlot.count))
		}
	}
	h.U64(uint64(s.lastCharacterID))
	for playerID, characterID := range s.characters.AllV1() {
		h.U64(uint64(playerID))
		h.U64(uint64(characterID))
	}
	for _, group := range s.groups.All() {
		h.U64(uint64(group.ID))
		h.Bool(group.ShareSight)
	}
	return h.Sum()
}

// HandleDirective takes the answer of the cluster to a request of the world for an engine: the
// zone or the zonelayer that was made is listed by the world, which is the one that knows which
// zones and zonelayers there are (R12). An engine that could not be made is not listed.
func (s *State) HandleDirective(
	_ *sim.Context, _ *sim.ActionRegistry[*State], d sim.DirectiveResponse,
) {
	if d.Kind != sim.DirectiveCreateEngine || len(d.Tag) == 0 {
		return
	}
	if d.Failure != "" {
		logging.Warn("the world asked for an engine that was not made", "failure", d.Failure)
		return
	}
	switch d.Tag[0] {
	case TagZone:
		s.AddZone(d.Engine)
	case TagZoneLayer:
		s.AddZoneLayer(d.Engine)
	}
}

// clone returns a copy of the data, with an empty event.
func (s *State) clone() *State {
	return &State{
		tick:        s.tick,
		tickMs:      s.tickMs,
		zones:       slices.Clone(s.zones),
		zoneLayers:  slices.Clone(s.zoneLayers),
		privateChat: s.privateChat.Clone(),
		inventories: s.inventories.CloneFunc(Inventory.Clone),

		lastCharacterID: s.lastCharacterID,
		characters:      s.characters.Clone(),
		characterNames:  s.characterNames.Clone(),
		groups:          s.groups.Clone(),
	}
}

var _ ReadOnlyWorldState = (*State)(nil)

var _ sim.DirectiveHandler[*State] = (*State)(nil)

// Inventory is the slots of one character, in order. It holds a slice, so it has a Clone (R13).
type Inventory struct {
	slots []InventorySlot
}

// Clone returns a copy that shares nothing with the inventory.
func (i Inventory) Clone() Inventory {
	return Inventory{slots: slices.Clone(i.slots)}
}

// InventorySlot is one slot of an inventory: a stack of items of one kind. A slot with a count of 0
// is empty.
type InventorySlot struct {
	itemID state.ItemID
	count  uint32
}

// ItemID is the kind of item that the slot holds.
func (i InventorySlot) ItemID() state.ItemID { return i.itemID }

// Count is how many items the slot holds; 0 is an empty slot.
func (i InventorySlot) Count() uint32 { return i.count }

// ReadOnlyWorldState is the read methods of the state of the world: what an action may use of a
// copy that another engine published, which it must never change (R5, R12).
type ReadOnlyWorldState interface {
	Hash() uint64
	ZoneIDs() []sim.StateID
	ZoneLayerIDs() []sim.StateID
}

// topUpInventorySlotsOfKind puts items in the slots that already hold the kind, in order, up to
// stackLimit in each, and returns how many are left.
func topUpInventorySlotsOfKind(
	slots []InventorySlot, itemID state.ItemID, left uint32, stackLimit uint32,
) uint32 {
	for i := range slots {
		if left == 0 {
			return 0
		}
		if slots[i].count == 0 || slots[i].itemID != itemID {
			continue
		}
		put := min(left, stackLimit-min(slots[i].count, stackLimit))
		slots[i].count += put
		left -= put
	}
	return left
}

// fillEmptyInventorySlots puts items in the empty slots, in order, up to stackLimit in each, and
// returns how many are left.
func fillEmptyInventorySlots(
	slots []InventorySlot, itemID state.ItemID, left uint32, stackLimit uint32,
) uint32 {
	for i := range slots {
		if left == 0 {
			return 0
		}
		if slots[i].count != 0 {
			continue
		}
		put := min(left, stackLimit)
		if put == 0 {
			return left
		}
		slots[i] = InventorySlot{itemID: itemID, count: put}
		left -= put
	}
	return left
}

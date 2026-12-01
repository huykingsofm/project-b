package world_test

import (
	"bytes"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

func TestAWorldStateComesBackAsItWasWrittenAndCutBytesAreAnError(t *testing.T) {
	st := world.NewState()
	st.AddItemToCharacter(3, 7, 120, 4, 99)
	st.AddItemToCharacter(4, 8, 5, 4, 99)
	st.SendPrivateMessage(world.NewPrivateChatMessage(1, 2, "psst", 5))
	for range 9 {
		st.AdvanceTick()
	}
	st.JoinPlayer(5, "An")
	st.JoinPlayer(6, "Bình")
	st.ForgetCharacter(1)
	st.JoinPlayer(7, "Cường") // the IDs go on from the last that was given: 3
	st.AddZone(2)
	st.AddZone(3)
	st.AddZone(2) // a zone it knows is not added again
	first := sim.NewStateID(state.ZoneLayerType, 1)
	st.AddZoneLayer(first)
	st.AddZoneLayer(sim.NewStateID(state.ZoneLayerType, 2))
	st.RemoveZoneLayer(first)

	var w binary.Writer
	st.Encode(&w)
	r := binary.NewReader(w.B)
	got, err := world.DecodeState(r, 1)
	if err != nil || r.Left() != 0 {
		t.Fatalf("error %v, %d bytes left", err, r.Left())
	}
	zones := []sim.StateID{2, 3}
	zoneLayers := []sim.StateID{sim.NewStateID(state.ZoneLayerType, 2)}
	if !slices.Equal(got.ZoneIDs(), zones) || !slices.Equal(got.ZoneLayerIDs(), zoneLayers) {
		t.Fatalf("the world knows zones %v and zonelayers %v", got.ZoneIDs(), got.ZoneLayerIDs())
	}
	if got.Hash() != st.Hash() {
		t.Fatal("the state that came back has another hash")
	}
	if id, ok := got.CharacterOfPlayer(7); !ok || id != 3 {
		t.Fatalf("the player 7 plays %d, %v; want 3", id, ok)
	}
	if _, ok := got.CharacterOfPlayer(5); ok {
		t.Fatal("a player that left has a character after the state came back")
	}
	var again binary.Writer
	got.Encode(&again)
	if !bytes.Equal(again.B, w.B) {
		t.Fatal("the state that came back is written differently")
	}
	if id, _ := got.JoinPlayer(8, "Dũng"); id != 4 {
		t.Fatalf("the next character is %d, want 4: the last ID was kept", id)
	}
	for n := range w.B { // every proper prefix
		if _, err := world.DecodeState(binary.NewReader(w.B[:n]), 1); err == nil {
			t.Fatalf("%d of %d bytes were read", n, len(w.B))
		}
	}
}

// worldBytes writes a world that knows the zonelayers (no zone).
func worldBytes(zoneLayers []sim.StateID) []byte {
	var w binary.Writer
	w.Uvarint(0) // its tick
	w.Uvarint(0) // the length of its tick: not told
	w.Uvarint(0) // no zone
	w.Uvarint(uint64(len(zoneLayers)))
	for _, id := range zoneLayers {
		w.Uvarint(uint64(id))
	}
	w.Uvarint(0) // no private message
	w.Uvarint(0) // no inventory
	w.Uvarint(0) // no character given
	w.Uvarint(0) // no player has a character
	w.Uvarint(0) // no group
	return w.B
}

func TestAWorldThatListsAZoneLayerThatCannotBeOneIsAnError(t *testing.T) {
	layer := func(n uint64) sim.StateID { return sim.NewStateID(state.ZoneLayerType, n) }
	aZone := sim.NewStateID(state.ZoneType, 1)
	good := worldBytes([]sim.StateID{layer(1), layer(3)})
	if _, err := world.DecodeState(binary.NewReader(good), 1); err != nil {
		t.Fatalf("zonelayers that are fine: %v", err)
	}
	for name, b := range map[string][]byte{
		"the number 0":            worldBytes([]sim.StateID{layer(0)}),
		"a zonelayer twice":       worldBytes([]sim.StateID{layer(2), layer(2)}),
		"a state of another type": worldBytes([]sim.StateID{aZone}),
	} {
		if _, err := world.DecodeState(binary.NewReader(b), 1); err == nil {
			t.Errorf("a world with %s was read", name)
		}
	}
}

func TestAWorldThatHasAPlayerTwiceOrACharacterBeyondTheLastIsAnError(t *testing.T) {
	bytesWith := func(last uint64, rows ...[2]uint64) []byte {
		var w binary.Writer
		w.Uvarint(0) // its tick
		w.Uvarint(0) // the length of its tick: not told
		w.Uvarint(0) // no zone
		w.Uvarint(0) // no zonelayer
		w.Uvarint(0) // no private message
		w.Uvarint(0) // no inventory
		w.Uvarint(last)
		w.Uvarint(uint64(len(rows)))
		for _, row := range rows {
			w.Uvarint(row[0])
			w.Uvarint(row[1])
			w.String("An")
		}
		w.Uvarint(0) // no group
		return w.B
	}
	if _, err := world.DecodeState(binary.NewReader(bytesWith(2, [2]uint64{5, 1})), 1); err != nil {
		t.Fatalf("a player with a character is an error: %v", err)
	}
	for name, b := range map[string][]byte{
		"a player twice":          bytesWith(3, [2]uint64{5, 1}, [2]uint64{5, 2}),
		"a character twice":       bytesWith(3, [2]uint64{5, 1}, [2]uint64{6, 1}),
		"the character 0":         bytesWith(3, [2]uint64{5, 0}),
		"a character beyond last": bytesWith(1, [2]uint64{5, 2}),
	} {
		if _, err := world.DecodeState(binary.NewReader(b), 1); err == nil {
			t.Errorf("%s was read", name)
		}
	}
}

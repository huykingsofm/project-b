package world_test

import (
	"bytes"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

func TestAWorldStateComesBackAsItWasWrittenAndCutBytesAreAnError(t *testing.T) {
	worldState := world.NewState()
	worldState.SendPrivateMessage(world.NewPrivateChatMessage(1, 2, "psst", 5))
	for range 9 {
		worldState.AdvanceTick()
	}
	worldState.CreateCharacterOfPlayer(5, "An")
	worldState.CreateCharacterOfPlayer(6, "Binh")
	worldState.ForgetCharacter(1)
	worldState.CreateCharacterOfPlayer(7, "Cuong") // the IDs go on from the last that was given: 3
	worldState.AddZone(2)
	worldState.AddZone(3)
	worldState.AddZone(2) // a zone it knows is not added again

	var writer binary.Writer
	worldState.Encode(&writer)
	reader := binary.NewReader(writer.B)
	got, err := world.DecodeState(reader, 1)
	if err != nil || reader.Left() != 0 {
		t.Fatalf("error %v, %d bytes left", err, reader.Left())
	}
	zones := []sim.StateID{2, 3}
	if !slices.Equal(got.ZoneIDs(), zones) {
		t.Fatalf("the world knows zones %v", got.ZoneIDs())
	}
	if got.Hash() != worldState.Hash() {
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
	if !bytes.Equal(again.B, writer.B) {
		t.Fatal("the state that came back is written differently")
	}
	if id, _ := got.CreateCharacterOfPlayer(8, "Dung"); id != 4 {
		t.Fatalf("the next character is %d, want 4: the last ID was kept", id)
	}
	for prefixLength := range writer.B { // every proper prefix
		if _, err := world.DecodeState(binary.NewReader(writer.B[:prefixLength]), 1); err == nil {
			t.Fatalf("%d of %d bytes were read", prefixLength, len(writer.B))
		}
	}
}

func TestAWorldThatHasAPlayerTwiceOrACharacterBeyondTheLastIsAnError(t *testing.T) {
	bytesWith := func(last uint64, rows ...[2]uint64) []byte {
		var writer binary.Writer
		writer.Uvarint(0) // its tick
		writer.Uvarint(0) // the length of its tick: not told
		writer.Uvarint(0) // its clock: never set
		writer.Uvarint(0)
		writer.Uvarint(0) // no zone
		writer.Uvarint(0) // no hidden engine
		writer.Uvarint(0) // no private message
		writer.Uvarint(last)
		writer.Uvarint(uint64(len(rows)))
		for _, row := range rows {
			writer.Uvarint(row[0])
			writer.Uvarint(row[1])
			writer.String("An")
		}
		writer.Uvarint(0) // no group
		return writer.B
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

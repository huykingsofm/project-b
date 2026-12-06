package zonelayer_test

import (
	"bytes"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// aStateWithEverything has characters with skills, items, a body that moved and what was said.
func aStateWithEverything(t testing.TB) *zonelayer.State {
	zoneLayerState := zonelayer.NewState(2, 1)
	for _, id := range []state.CharacterID{1, 2} {
		character, err := zonelayer.NewCharacter(
			id, "Binh", state.CharacterStats{MaxHealth: 100, WalkSpeedPerSecond: 250, Radius: 256})
		if err != nil {
			t.Fatal(err)
		}
		character.SetSkills(state.Skills{{
			ID: action.NormalAttackSkillID, ReadyAtTick: 1000 + uint64(id),
		}})
		zoneLayerState.AddCharacterEntity(character, state.Vec{X: 2 * tile, Y: 2 * tile})
	}
	zoneLayerState.StartCharacterActivity(1, action.DragonFlightChargeActivity{
		Toward: state.Vec{X: 5 * tile, Y: tile}, StartTick: 2, HoldEndTick: 32,
	}, state.Vec{X: 5 * tile, Y: tile})
	zoneLayerState.StartCharacterActivity(2, action.WalkActivity{}, state.Vec{})
	zoneLayerState.AddItemEntity(
		7, 5, state.Vec{X: 3 * tile, Y: 3 * tile}, state.Vec{X: 3 * tile, Y: 3 * tile}, 90,
	)
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	to := state.Vec{X: 2*tile + 3, Y: 2 * tile}
	zoneLayerState.MoveEntityAlong(body.ID(), []state.Vec{to}, 0)
	zoneLayerState.DamageEntity(body.ID(), 30, 0)
	zoneLayerState.SendMessage(zonelayer.NewChatMessage(1, "xin chào", 4))
	for range 12 {
		zoneLayerState.AdvanceTick()
	}
	return zoneLayerState
}

func TestAZoneLayerStateComesBackAsItWasWrittenAndCutBytesAreAnError(t *testing.T) {
	zoneLayerState := aStateWithEverything(t)
	var writer binary.Writer
	if err := zoneLayerState.Encode(&writer); err != nil {
		t.Fatal(err)
	}
	reader := binary.NewReader(writer.B)
	got, err := zonelayer.DecodeState(
		reader, 1, action.ActivityDecoder{}, action.SkillEntityDetailDecoder{},
	)
	if err != nil || reader.Left() != 0 {
		t.Fatalf("error %v, %d bytes left", err, reader.Left())
	}
	if got.Hash() != zoneLayerState.Hash() {
		t.Fatal("the state that came back has another hash")
	}
	if got.WorldID() != 1 || got.ZoneID() != 2 {
		t.Fatalf("the zonelayer knows zone %d and world %d", got.ZoneID(), got.WorldID())
	}
	var again binary.Writer
	if err := got.Encode(&again); err != nil || !bytes.Equal(again.B, writer.B) {
		t.Fatalf("the state that came back is written differently: %v", err)
	}
	if got.CharacterCount() != 2 {
		t.Fatalf("%d characters came back, want 2", got.CharacterCount())
	}
	// the state goes on as the original does: a new entity takes the ID that it would have
	// taken
	if action, b := zoneLayerState.AddItemEntity(
		8, 1, state.Vec{X: tile, Y: tile}, state.Vec{X: tile, Y: tile}, 0,
	),
		got.AddItemEntity(
			8, 1, state.Vec{X: tile, Y: tile}, state.Vec{X: tile, Y: tile}, 0,
		); action != b {
		t.Fatalf("the next entity gets the ID %d, and %d in the original", b, action)
	}
	for prefixLength := range writer.B { // every proper prefix
		cutReader := binary.NewReader(writer.B[:prefixLength])
		if _, err := zonelayer.DecodeState(
			cutReader, 1, action.ActivityDecoder{}, action.SkillEntityDetailDecoder{},
		); err == nil {
			t.Fatalf("%d of %d bytes were read", prefixLength, len(writer.B))
		}
	}
}

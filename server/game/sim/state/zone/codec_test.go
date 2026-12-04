package zone_test

import (
	"bytes"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	"github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

func TestAZoneStateComesBackAsItWasWrittenWithItsMap(t *testing.T) {
	zoneState := newState(t)
	zoneState.AddZoneLayer(4, 50)
	zoneState.AddZoneLayer(5, 20)
	zoneState.AddSpawner(
		state.SpawnerSpec{
			Species: state.SpeciesRabbit, Center: state.Vec{X: 800, Y: 800}, Radius: 100,
			MaxAlive: 3, RefillEveryTicks: 5,
		},
		state.CharacterTemplate{
			Species: state.SpeciesRabbit, Name: "rabbit", Stats: state.CharacterStats{Radius: 16},
		},
		state.Group{ID: 3, ShareSight: true},
	)
	zoneState.SendMessage(zone.NewChatMessage(1, "hello zone", 3))
	for range 7 {
		zoneState.AdvanceTick()
	}

	var writer binary.Writer
	if err := zoneState.Encode(&writer); err != nil {
		t.Fatal(err)
	}
	reader := binary.NewReader(writer.B)
	got, err := zone.DecodeState(reader, 1, action.SkillDecoder{})
	if err != nil || reader.Left() != 0 {
		t.Fatalf("error %v, %d bytes left", err, reader.Left())
	}
	if got.Hash() != zoneState.Hash() {
		t.Fatal("the state that came back has another hash")
	}
	if got.WorldID() != zoneState.WorldID() || got.WorldID() == 0 {
		t.Fatalf("the zone knows world %d", got.WorldID())
	}
	if exit, ok := got.ExitEntityByID(1); !ok || exit.Area() != eastEdge {
		t.Fatalf("the zone came back with the exit %+v, %v", exit, ok)
	}
	if spawner, ok := firstSpawner(got); !ok || spawner.Spec().MaxAlive != 3 {
		t.Fatalf("the zone came back with the spawner %+v, %v", spawner, ok)
	}
	if got.TileMap().Free(state.Vec{X: -1}) {
		t.Fatal("the map came back wrong")
	}
	var again binary.Writer
	if err := got.Encode(&again); err != nil || !bytes.Equal(again.B, writer.B) {
		t.Fatalf("the state that came back is written differently: %v", err)
	}
	for prefixLength := range writer.B { // every proper prefix
		cut := binary.NewReader(writer.B[:prefixLength])
		if _, err := zone.DecodeState(cut, 1, action.SkillDecoder{}); err == nil {
			t.Fatalf("%d of %d bytes were read", prefixLength, len(writer.B))
		}
	}
}

func firstSpawner(readOnlyZoneState zone.ReadOnlyZoneState) (entity.SpawnerEntity, bool) {
	for spawner := range readOnlyZoneState.SpawnerEntities() {
		return spawner, true
	}
	return entity.SpawnerEntity{}, false
}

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
	st := newState(t)
	st.AddZoneLayer(4, 50)
	st.AddZoneLayer(5, 20)
	st.AddSpawner(
		state.SpawnerSpec{
			Species: state.SpeciesRabbit, Center: state.Vec{X: 800, Y: 800}, Radius: 100,
			MaxAlive: 3, RefillEveryTicks: 5,
		},
		state.CharacterTemplate{Species: state.SpeciesRabbit, Name: "rabbit", Radius: 16},
		state.Group{ID: 3, ShareSight: true},
	)
	st.SendMessage(zone.NewChatMessage(1, "hello zone", 3))
	for range 7 {
		st.AdvanceTick()
	}

	var w binary.Writer
	if err := st.Encode(&w); err != nil {
		t.Fatal(err)
	}
	r := binary.NewReader(w.B)
	got, err := zone.DecodeState(r, 1, action.SkillDecoder{})
	if err != nil || r.Left() != 0 {
		t.Fatalf("error %v, %d bytes left", err, r.Left())
	}
	if got.Hash() != st.Hash() {
		t.Fatal("the state that came back has another hash")
	}
	if got.WorldID() != st.WorldID() || got.WorldID() == 0 {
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
	if err := got.Encode(&again); err != nil || !bytes.Equal(again.B, w.B) {
		t.Fatalf("the state that came back is written differently: %v", err)
	}
	for n := range w.B { // every proper prefix
		cut := binary.NewReader(w.B[:n])
		if _, err := zone.DecodeState(cut, 1, action.SkillDecoder{}); err == nil {
			t.Fatalf("%d of %d bytes were read", n, len(w.B))
		}
	}
}

func firstSpawner(st zone.ReadOnlyZoneState) (entity.SpawnerEntity, bool) {
	for spawner := range st.SpawnerEntities() {
		return spawner, true
	}
	return entity.SpawnerEntity{}, false
}

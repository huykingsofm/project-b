package entity_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// zoneKinds are the kinds that a zone holds.
var zoneKinds = []state.KindID{state.ExitKindID}

func anExit() entity.ExitEntity {
	return entity.NewExitEntity(
		state.EntityID(5),
		state.Rect{Min: state.Vec{X: 9000, Y: 0}, Max: state.Vec{X: 9999, Y: 4999}}, 2,
		state.Vec{X: 1, Y: 2},
	)
}

func TestAnExitIsAnAreaAndItsPositionAndReachCoverIt(t *testing.T) {
	exit := anExit()
	if got := exit.BoundingBox(); got != exit.Area() {
		t.Fatalf("BoundingBox = %+v, want the area", got)
	}
	if got := exit.Position(); got != (state.Vec{X: 9499, Y: 2499}) {
		t.Fatalf("Position = %+v, want the middle of the area", got)
	}
	if !exit.Contains(state.Vec{X: 9500, Y: 3500}) || exit.Contains(state.Vec{X: 8500, Y: 3500}) {
		t.Fatal("Contains does not follow the area")
	}
	arrival := state.Vec{X: 1, Y: 2}
	if exit.KindID() != state.ExitKindID || exit.ToZoneID() != 2 || exit.Arrival() != arrival {
		t.Fatal("the accessors do not say what the exit was made of")
	}
}

func TestAnExitMovedKeepsItsSizeAndItsArrivalAndTheOriginalDoesNotChange(t *testing.T) {
	exit := anExit()
	to := state.Vec{X: 4500, Y: 4500}
	moved := exit.MovedTo(to).(entity.ExitEntity)
	if moved.Position() != to || exit.Position() == to {
		t.Fatalf("moved to %+v (original at %+v), want %+v", moved.Position(), exit.Position(), to)
	}
	if moved.Area().Max.Y-moved.Area().Min.Y != 4999 || moved.Arrival() != exit.Arrival() {
		t.Fatalf("moving the exit changed its size or its arrival: %+v", moved)
	}
}

func TestTheHashOfAnExitDependsOnWhereItLeadsAndWhereItArrives(t *testing.T) {
	hash := func(exitEntity entity.ExitEntity) uint64 {
		hasher := sim.NewHasher()
		exitEntity.Hash(&hasher)
		return hasher.Sum()
	}
	exit := anExit()
	other := entity.NewExitEntity(exit.ID(), exit.Area(), 3, exit.Arrival())
	late := entity.NewExitEntity(exit.ID(), exit.Area(), exit.ToZoneID(), state.Vec{X: 9, Y: 9})
	if hash(exit) != hash(anExit()) || hash(exit) == hash(other) || hash(exit) == hash(late) {
		t.Fatal("the hash does not follow the zone it leads to and the place it arrives at")
	}
}

func TestAnExitComesBackAsItWasWrittenAndCutBytesAndOtherKindsAreAnError(t *testing.T) {
	var writer binary.Writer
	if err := entity.Encode(&writer, anExit()); err != nil {
		t.Fatal(err)
	}
	reader := binary.NewReader(writer.B)
	got, err := entity.Decode(reader, 1, zoneKinds, action.SkillDecoder{})
	if err != nil || reader.Left() != 0 || !reflect.DeepEqual(got, anExit()) {
		t.Fatalf("came back as %+v, error %v, %d bytes left", got, err, reader.Left())
	}
	for prefixLength := range writer.B {
		cut := binary.NewReader(writer.B[:prefixLength])
		if _, err := entity.Decode(cut, 1, zoneKinds, action.SkillDecoder{}); err == nil {
			t.Fatalf("%d of %d bytes were read", prefixLength, len(writer.B))
		}
	}
	if err := entity.Encode(&binary.Writer{}, nil); !errors.Is(err, entity.ErrNoCodec) {
		t.Fatalf("nil: %v", err)
	}
	var item binary.Writer
	item.Uvarint(uint64(state.ItemKindID)) // a kind that a zone does not hold
	_, err = entity.Decode(binary.NewReader(item.B), 1, zoneKinds, action.SkillDecoder{})
	if !errors.Is(err, entity.ErrKindNotHeld) {
		t.Fatalf("an item in a zone: %v", err)
	}
}

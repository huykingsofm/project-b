package entity_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// aLayerEntityID is the ID of the entity that the zonelayer gave the number local.
func aLayerEntityID(local uint64) state.EntityID { return state.EntityID(local) }

// everyKind is the kinds that a state could hold, all of them.
var everyKind = []state.KindID{
	state.CharacterKindID, state.ItemKindID, state.StaticKindID, state.ExitKindID,
	state.RabbitCorpseKindID, state.DeerCorpseKindID, state.SkillEntityKindID,
}

func everyEntity() []state.Entity {
	at := state.Vec{X: -300, Y: 9000}
	return []state.Entity{
		entity.NewCharacterEntity(aLayerEntityID(3), at, 256, 80, 100, 30, 50),
		entity.NewItemEntity(aLayerEntityID(4), at, 7, 5, 90),
		entity.NewStaticEntity(aLayerEntityID(5), state.StaticSpec{
			TypeID: 12, Origin: state.Vec{X: 160, Y: 96}, Width: 6, Height: 2, Scale: 1120,
			Collision: []state.CellOffset{
				{DX: 0, DY: 0}, {DX: 0, DY: 1}, {DX: 5, DY: 0}, {DX: 5, DY: 1},
			},
		}),
		entity.NewSkillEntity(
			aLayerEntityID(6), action.DragonFlightSkillID, 7, 40, at, 192,
			action.DragonFlightEntityDetail{
				Origin: at, Toward: state.Vec{X: 900, Y: 300}, StartUnits: 42, RangeUnits: 400,
				RadiusUnits: 64, SpeedPerSecond: 406, UnitsPerTick: 20, TravelledUnits: 80,
			},
		),
	}
}

func TestEveryKindOfEntityHasADecoderAndComesBackAsItWas(t *testing.T) {
	for _, heldEntity := range everyEntity() {
		var writer binary.Writer
		if err := entity.Encode(&writer, heldEntity); err != nil {
			t.Fatalf("%T: %v", heldEntity, err)
		}
		reader := binary.NewReader(writer.B)
		got, err := entity.Decode(reader, 1, everyKind, action.SkillEntityDetailDecoder{})
		if err != nil || reader.Left() != 0 || !reflect.DeepEqual(got, heldEntity) {
			t.Fatalf(
				"%T came back as %+v, error %v, %d bytes left", heldEntity, got, err, reader.Left(),
			)
		}
		for prefixLength := range writer.B { // every proper prefix
			cut := binary.NewReader(writer.B[:prefixLength])
			_, err := entity.Decode(cut, 1, everyKind, action.SkillEntityDetailDecoder{})
			if err == nil {
				t.Fatalf("%T: %d of %d bytes were read", heldEntity, prefixLength, len(writer.B))
			}
		}
	}
}

func TestANilEntityAndANumberThatIsNoKindAreRefused(t *testing.T) {
	var writer binary.Writer
	if err := entity.Encode(&writer, nil); !errors.Is(
		err, entity.ErrNoCodec,
	) || len(writer.B) != 0 {
		t.Fatalf("a nil entity: %v, %d bytes written", err, len(writer.B))
	}
	writer.Uvarint(99)
	_, err := entity.Decode(
		binary.NewReader(writer.B), 1, everyKind, action.SkillEntityDetailDecoder{},
	)
	if !errors.Is(err, entity.ErrUnknownKind) {
		t.Fatalf("the number 99: %v, want ErrUnknownKind", err)
	}
}

func TestAKindThatTheStateDoesNotHoldIsRefused(t *testing.T) {
	var writer binary.Writer
	item := entity.NewItemEntity(aLayerEntityID(4), state.Vec{}, 7, 5, 90)
	if err := entity.Encode(&writer, item); err != nil {
		t.Fatal(err)
	}
	only := []state.KindID{state.ExitKindID}
	_, err := entity.Decode(binary.NewReader(writer.B), 1, only, nil)
	if !errors.Is(err, entity.ErrKindNotHeld) {
		t.Fatalf("an item read by a state that holds exits: %v, want ErrKindNotHeld", err)
	}
}

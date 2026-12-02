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
	state.RabbitCorpseKindID,
}

func everyEntity() []state.Entity {
	at := state.Vec{X: -300, Y: 9000}
	return []state.Entity{
		entity.NewCharacterEntity(aLayerEntityID(3), at, 256, 80, 100),
		entity.NewItemEntity(aLayerEntityID(4), at, 7, 5, 90),
		entity.NewStaticEntity(aLayerEntityID(5), state.StaticSpec{
			TypeID: 12, Origin: state.Vec{X: 160, Y: 96}, Width: 6, Height: 2, Scale: 1120,
			Collision: []state.CellOffset{
				{DX: 0, DY: 0}, {DX: 0, DY: 1}, {DX: 5, DY: 0}, {DX: 5, DY: 1},
			},
		}),
	}
}

func TestEveryKindOfEntityHasADecoderAndComesBackAsItWas(t *testing.T) {
	for _, e := range everyEntity() {
		var w binary.Writer
		if err := entity.Encode(&w, e); err != nil {
			t.Fatalf("%T: %v", e, err)
		}
		r := binary.NewReader(w.B)
		got, err := entity.Decode(r, 1, everyKind, action.SkillDecoder{})
		if err != nil || r.Left() != 0 || !reflect.DeepEqual(got, e) {
			t.Fatalf("%T came back as %+v, error %v, %d bytes left", e, got, err, r.Left())
		}
		for n := range w.B { // every proper prefix
			cut := binary.NewReader(w.B[:n])
			if _, err := entity.Decode(cut, 1, everyKind, action.SkillDecoder{}); err == nil {
				t.Fatalf("%T: %d of %d bytes were read", e, n, len(w.B))
			}
		}
	}
}

func TestANilEntityAndANumberThatIsNoKindAreRefused(t *testing.T) {
	var w binary.Writer
	if err := entity.Encode(&w, nil); !errors.Is(err, entity.ErrNoCodec) || len(w.B) != 0 {
		t.Fatalf("a nil entity: %v, %d bytes written", err, len(w.B))
	}
	w.Uvarint(99)
	_, err := entity.Decode(binary.NewReader(w.B), 1, everyKind, action.SkillDecoder{})
	if !errors.Is(err, entity.ErrUnknownKind) {
		t.Fatalf("the number 99: %v, want ErrUnknownKind", err)
	}
}

func TestAKindThatTheStateDoesNotHoldIsRefused(t *testing.T) {
	var w binary.Writer
	item := entity.NewItemEntity(aLayerEntityID(4), state.Vec{}, 7, 5, 90)
	if err := entity.Encode(&w, item); err != nil {
		t.Fatal(err)
	}
	only := []state.KindID{state.ExitKindID}
	_, err := entity.Decode(binary.NewReader(w.B), 1, only, action.SkillDecoder{})
	if !errors.Is(err, entity.ErrKindNotHeld) {
		t.Fatalf("an item read by a state that holds exits: %v, want ErrKindNotHeld", err)
	}
}

package entity_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
)

func TestEveryKindHasItsOwnIDAndNoneIsZero(t *testing.T) {
	all := []state.Entity{entity.NewCharacterEntity(0, state.Vec{}, 0, 0, 0, 0, 0),
		entity.NewItemEntity(0, state.Vec{}, 0, 0, 0),
		entity.NewStaticEntity(0, state.StaticSpec{}),
		entity.NewSkillEntity(
			0, action.DragonFlightSkillID, 0, 0, state.Vec{}, 0, action.DragonFlightEntityDetail{},
		)}
	seen := map[state.KindID]state.Entity{}
	for _, event := range all {
		if event.KindID() == 0 {
			t.Fatalf("%T has the kind 0", event)
		}
		if other, ok := seen[event.KindID()]; ok {
			t.Fatalf("%T and %T have the same kind %d", event, other, event.KindID())
		}
		seen[event.KindID()] = event
	}
}

func TestTheBoundingBoxComesFromThePositionAndTheRadius(t *testing.T) {
	characterEntity := entity.NewCharacterEntity(
		aLayerEntityID(1), state.Vec{X: 5000, Y: 4000}, 2000, 0, 0, 0, 0,
	)
	want := state.Rect{Min: state.Vec{X: 3000, Y: 2000}, Max: state.Vec{X: 7000, Y: 6000}}
	if got := characterEntity.BoundingBox(); got != want {
		t.Fatalf("BoundingBox = %+v, want %+v", got, want)
	}
	if got := (entity.NewItemEntity(0, state.Vec{X: 5, Y: 4}, 0, 0,
		0)).BoundingBox(); got.Min != got.Max {
		t.Fatalf("an item of radius 0 fills more than its tile: %+v", got)
	}
}

func TestTheHashDependsOnWhatTheEntityIsMadeOf(t *testing.T) {
	hash := func(entity state.Entity) uint64 {
		hasher := sim.NewHasher()
		entity.Hash(&hasher)
		return hasher.Sum()
	}
	itemEntity := entity.NewItemEntity(aLayerEntityID(1), state.Vec{X: 1, Y: 1}, 5, 0, 0)
	firstHash := hash(itemEntity)
	secondHash := hash(itemEntity)
	if firstHash != secondHash {
		t.Fatal("the same entity hashes differently")
	}
	for name, b := range map[string]state.Entity{
		"item kind": entity.NewItemEntity(aLayerEntityID(1), state.Vec{X: 1, Y: 1}, 6, 0, 0),
		"position":  entity.NewItemEntity(aLayerEntityID(1), state.Vec{X: 2, Y: 1}, 5, 0, 0),
		"entity kind": entity.NewCharacterEntity(
			aLayerEntityID(1), state.Vec{X: 1, Y: 1}, 0, 0, 0, 0, 0,
		),
	} {
		if hash(itemEntity) == hash(b) {
			t.Fatalf("a different %s hashes the same", name)
		}
	}
}

func TestEveryKindCanBeMovedAndTheOriginalDoesNotChange(t *testing.T) {
	to := state.Vec{X: 4500, Y: 4500}
	for _, heldEntity := range []state.Entity{
		entity.NewCharacterEntity(0, state.Vec{X: 1, Y: 1}, 0, 0, 0, 0, 0),
		entity.NewItemEntity(0, state.Vec{X: 1, Y: 1}, 0, 0, 0),
	} {
		moved := heldEntity.MovedTo(to)
		if moved.Position() != to {
			t.Fatalf("%T moved to %+v, want %+v", heldEntity, moved.Position(), to)
		}
		if heldEntity.Position() == to {
			t.Fatalf("moving a %T changed the original", heldEntity)
		}
	}
}

func TestACharacterCanBeDamagedAndHealedWithinItsHealth(t *testing.T) {
	var damageableEntity state.DamageableEntity = entity.NewCharacterEntity(
		0, state.Vec{}, 0, 10, 10, 0, 0,
	)
	hurt := damageableEntity.OnDamage(4)
	if hurt.Health() != 6 || damageableEntity.Health() != 10 {
		t.Fatalf(
			"after 4 damage: %d (original %d), want 6 and 10", hurt.Health(),
			damageableEntity.Health(),
		)
	}
	if got := hurt.OnDamage(100).Health(); got != 0 {
		t.Fatalf("health after a big hit = %d, want 0", got)
	}
	if got := hurt.OnHeal(100).Health(); got != 10 {
		t.Fatalf("health after a big heal = %d, want 10", got)
	}
}

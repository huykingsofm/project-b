package zonelayer_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// aPopulatedZoneLayer holds 150 characters, each with an item on the ground by it.
func aPopulatedZoneLayer() (*zonelayer.State, state.EntityID, state.EntityID) {
	st := newState()
	var body, item state.EntityID
	for i := range 150 {
		at := state.Vec{X: int32(1000 + 40*i), Y: 2500}
		character := newCharacter(state.CharacterID(i+1), "Binh", 100, 250, 256)
		body = st.AddCharacterEntity(character, at)
		item = st.AddItemEntity(state.ItemID(i%9+1), 3, at, 500)
	}
	return st, body, item
}

// BenchmarkMethods is each method of the state that an action calls, on a zonelayer of 150
// characters. A method that makes something is measured with the one that takes it away, in the
// same run, so that the state is the same at each; the name says both.
func BenchmarkMethods(b *testing.B) {
	st, body, item := aPopulatedZoneLayer()
	at := state.Vec{X: 3000, Y: 2500}
	extra := newCharacter(1000, "Binh", 100, 250, 256)
	text := zonelayer.NewChatMessage(1, "hello", 10)

	b.Run("CharacterByID", func(b *testing.B) {
		for b.Loop() {
			st.CharacterByID(75)
		}
	})
	b.Run("EntityByID", func(b *testing.B) {
		for b.Loop() {
			st.EntityByID(body)
		}
	})
	b.Run("ItemEntityByID", func(b *testing.B) {
		for b.Loop() {
			st.ItemEntityByID(item)
		}
	})
	b.Run("CharacterEntityByCharacterID", func(b *testing.B) {
		for b.Loop() {
			st.CharacterEntityByCharacterID(75)
		}
	})
	b.Run("CooldownUntil", func(b *testing.B) {
		for b.Loop() {
			st.CooldownUntil(75, 1)
		}
	})
	b.Run("SetCooldown", func(b *testing.B) {
		for b.Loop() {
			st.SetCooldown(75, 1, 40)
		}
	})
	b.Run("EntityIDsOfKind", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			st.EntityIDsOfKind(state.ItemKindID)
		}
	})
	b.Run("AddCharacterEntity and RemoveCharacterEntityToMove", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			st.AddCharacterEntity(extra, at)
			st.RemoveCharacterEntityToMove(extra.CharacterID())
			st.TakeEvents()
		}
	})
	b.Run("AddCharacterEntity and RemoveCharacterEntityFromWorld", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			st.AddCharacterEntity(extra, at)
			st.RemoveCharacterEntityFromWorld(extra.CharacterID())
			st.TakeEvents()
		}
	})
	b.Run("CharacterIDsWithPlayer", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			st.CharacterIDsWithPlayer()
		}
	})
	b.Run("AddItemEntity and RemoveItemEntity", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			id := st.AddItemEntity(7, 1, at, 0)
			st.RemoveItemEntity(id)
			st.TakeEvents()
		}
	})
	b.Run("DamageEntity", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			st.DamageEntity(body, 0)
			st.TakeEvents()
		}
	})
	b.Run("HealAllEntities", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			st.HealAllEntities(1)
			st.TakeEvents()
		}
	})
	b.Run("SendMessage", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			st.SendMessage(text)
			st.TakeEvents()
		}
	})
}

// BenchmarkView is what a viewer is told of a zonelayer of 150 characters with an item by each (300
// entities).
func BenchmarkView(b *testing.B) {
	st, _, _ := aPopulatedZoneLayer()
	at := state.Vec{X: 1000 + 40*74, Y: 2500} // the character 75
	for _, sight := range []int32{1024, zonelayer.MaxSightUnits} {
		tags := seeing(75, at, sight)
		b.Run(fmt.Sprintf("View/sight=%d", sight), func(b *testing.B) {
			b.ReportAllocs()
			held := 0
			for b.Loop() {
				held = len(st.View(tags).Entities)
			}
			b.ReportMetric(float64(held), "entities")
		})
	}
}

// BenchmarkAreaQuery is the entities in an area of 600 by 600 units, found through the grid and by
// walking every entity, on a zonelayer of n characters with an item by each, spread over the map
// of 400 by 400 cells. The area is the one that a bot or an attack looks at.
func BenchmarkAreaQuery(b *testing.B) {
	for _, n := range []int{150, 500, 2000} {
		st := newState()
		r := rand.New(rand.NewPCG(1, 2))
		for i := range n {
			at := state.Vec{X: r.Int32N(6000) + 100, Y: r.Int32N(6000) + 100}
			st.AddCharacterEntity(newCharacter(state.CharacterID(i+1), "Binh", 100, 250, 24), at)
			st.AddItemEntity(7, 1, at, 0)
		}
		areas := make([]state.Rect, 1024)
		for i := range areas {
			areas[i] = square(r.Int32N(5800)+100, r.Int32N(5800)+100, 600)
		}
		b.Run(fmt.Sprintf("EntityIDsInArea/characters=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			found, i := 0, 0
			for b.Loop() {
				for range st.EntityIDsInArea(areas[i%len(areas)]) {
					found++
				}
				i++
			}
		})
		b.Run(fmt.Sprintf("CharacterEntityIDsNear/characters=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			found, i := 0, 0
			for b.Loop() {
				area := areas[i%len(areas)]
				for range st.CharacterEntityIDsNear(
					state.Vec{X: area.Min.X + 300, Y: area.Min.Y + 300}, 300,
				) {
					found++
				}
				i++
			}
		})
		b.Run(fmt.Sprintf("walking every entity/characters=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			found, i := 0, 0
			for b.Loop() {
				area := areas[i%len(areas)]
				for _, id := range st.EntityIDs() {
					if e, _ := st.EntityByID(id); e.BoundingBox().Intersects(area) {
						found++
					}
				}
				i++
			}
		})
	}
}

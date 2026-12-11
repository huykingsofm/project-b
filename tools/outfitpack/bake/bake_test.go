package bake_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/huykingsofm/project-b/tools/outfitpack/bake"
	"github.com/huykingsofm/project-b/tools/worldpush/worldart"
)

const cell = 8

// handoverOf is a handover with one action of one frame, every heading drawing the sword with the
// layer, a socket in the middle of the cell, no turn and the line of occlusion at the row.
func handoverOf(layer string, line float64) (bake.Handover, bake.HandoverAction) {
	rows := len(worldart.ActorHeadings)
	action := bake.HandoverAction{Frames: 1}
	handover := bake.Handover{
		Cell: [2]int{cell, cell},
		Weapon: bake.HandoverWeapon{
			Cell: [2]int{cell, cell}, Pivot: [2]float64{cell / 2, cell / 2},
		},
	}
	for row := range rows {
		handover.Directions = append(handover.Directions, bake.HandoverDirection{Row: row})
		handover.Weapon.Layers = append(handover.Weapon.Layers, layer)
		action.Sockets = append(action.Sockets, [][2]float64{{cell / 2, cell / 2}})
		action.SocketAngles = append(action.SocketAngles, []float64{0})
		action.WeaponOcclusionY = append(action.WeaponOcclusionY, []float64{line})
	}
	return handover, action
}

// atlasWith is an atlas of one frame whose pixel at (x, y) of each heading is painted.
func atlasWith(x, y int, paint color.NRGBA) *image.NRGBA {
	atlas := image.NewNRGBA(image.Rect(0, 0, cell, len(worldart.ActorHeadings)*cell))
	for row := range worldart.ActorHeadings {
		atlas.SetNRGBA(x, row*cell+y, paint)
	}
	return atlas
}

func TestTheSwordBehindTheBodyIsHiddenByIt(t *testing.T) {
	red, blue := color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}
	handover, action := handoverOf("behind-body", 0)
	body, sword := atlasWith(4, 4, blue), atlasWith(4, 4, red)
	equipped, err := bake.Equipped(body, sword, handover, action)
	if err != nil {
		t.Fatal(err)
	}
	if got := equipped.NRGBAAt(4, 4); got != blue {
		t.Errorf("the pixel where both are is %v, want the body %v", got, blue)
	}
	if got := equipped.NRGBAAt(4, 3); got.A != 0 {
		t.Errorf("a pixel where none is is %v", got)
	}
}

func TestTheSwordOverTheBodyIsDrawnInFrontOnlyBelowTheLine(t *testing.T) {
	red, blue := color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}
	handover, action := handoverOf("over-body", 4)
	body := atlasWith(4, 2, blue)
	for row := range worldart.ActorHeadings {
		body.SetNRGBA(4, row*cell+6, blue)
	}
	sword := atlasWith(4, 2, red)
	for row := range worldart.ActorHeadings {
		sword.SetNRGBA(4, row*cell+6, red)
	}
	equipped, err := bake.Equipped(body, sword, handover, action)
	if err != nil {
		t.Fatal(err)
	}
	if got := equipped.NRGBAAt(4, 2); got != blue {
		t.Errorf("above the line the pixel is %v, want the body %v", got, blue)
	}
	if got := equipped.NRGBAAt(4, 6); got != red {
		t.Errorf("below the line the pixel is %v, want the sword %v", got, red)
	}
}

func TestAnAtlasThatIsNotTheSizeOfItsFramesIsRefused(t *testing.T) {
	handover, action := handoverOf("behind-body", 0)
	sword := atlasWith(0, 0, color.NRGBA{A: 255})
	atlas := image.NewNRGBA(image.Rect(0, 0, cell, cell))
	if _, err := bake.Equipped(atlas, sword, handover, action); err == nil {
		t.Error("an atlas of one heading was drawn")
	}
}

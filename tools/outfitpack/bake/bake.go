package bake

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

const (
	layerBehind = "behind-body"
	layerOver   = "over-body"
)

// Equipped draws the sword into the atlas of the body of an action: a cell for each frame (a
// column) and each heading (a row). The sword is turned by the angle of the frame around its pivot,
// put on the socket, and drawn under the body, or, for a heading whose layer is `over-body`, under
// it above the line of the frame and over it below.
func Equipped(
	body, sword *image.NRGBA, handover Handover, action HandoverAction,
) (*image.NRGBA, error) {
	cellWidth, cellHeight := handover.Cell[0], handover.Cell[1]
	rows := len(handover.Directions)
	if body.Bounds().Dx() != action.Frames*cellWidth || body.Bounds().Dy() != rows*cellHeight {
		return nil, fmt.Errorf("the atlas is %v pixels, want %d by %d", body.Bounds().Size(),
			action.Frames*cellWidth, rows*cellHeight)
	}
	weapon := handover.Weapon
	if sword.Bounds().Dx() != weapon.Cell[0] || sword.Bounds().Dy() != rows*weapon.Cell[1] ||
		len(weapon.Layers) != rows || len(action.Sockets) != rows ||
		len(action.SocketAngles) != rows || len(action.WeaponOcclusionY) != rows {
		return nil, fmt.Errorf("the sword does not have a cell, a layer, a socket, an angle " +
			"and a line for each of the headings")
	}
	out := image.NewNRGBA(body.Bounds())
	for row := range rows {
		if len(action.Sockets[row]) != action.Frames ||
			len(action.SocketAngles[row]) != action.Frames ||
			len(action.WeaponOcclusionY[row]) != action.Frames {
			return nil, fmt.Errorf("the heading %d has not a socket, an angle and a line for each "+
				"of the %d frames", row, action.Frames)
		}
		for frame := 0; frame < action.Frames; frame++ {
			cell := image.Rect(
				frame*cellWidth, row*cellHeight, (frame+1)*cellWidth, (row+1)*cellHeight,
			)
			blade := turned(
				sword, row, weapon, action.Sockets[row][frame], action.SocketAngles[row][frame],
				cellWidth, cellHeight,
			)
			border := cellHeight
			switch weapon.Layers[row] {
			case layerBehind:
			case layerOver:
				border = int(math.Round(action.WeaponOcclusionY[row][frame]))
			default:
				return nil, fmt.Errorf(
					"the layer %q of the heading %d is none", weapon.Layers[row], row,
				)
			}
			over(out, blade, cell, 0, clampLine(border, cellHeight))
			over(out, body.SubImage(cell).(*image.NRGBA), cell, 0, cellHeight)
			if border < cellHeight {
				over(out, blade, cell, clampLine(border, cellHeight), cellHeight)
			}
		}
	}
	return out, nil
}

func clampLine(line, height int) int { return min(max(line, 0), height) }

// turned is the cell of the sword of a heading, turned clockwise by the angle (in degrees) around
// its pivot, with the pivot on the socket, in a cell of the body.
func turned(
	sword *image.NRGBA, row int, weapon HandoverWeapon, socket [2]float64, angle float64,
	width, height int,
) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, width, height))
	cos, sin := math.Cos(angle*math.Pi/180), math.Sin(angle*math.Pi/180)
	top := row * weapon.Cell[1]
	for y := range height {
		for x := range width {
			dx, dy := float64(x)+0.5-socket[0], float64(y)+0.5-socket[1]
			// the inverse of a clockwise turn, with y going down
			sx := weapon.Pivot[0] + dx*cos + dy*sin
			sy := weapon.Pivot[1] - dx*sin + dy*cos
			out.SetNRGBA(x, y, sample(sword, sx, sy, top, weapon.Cell))
		}
	}
	return out
}

// sample is the colour at a point of the cell of the sword, from its four nearest pixels, with the
// colours weighed by their alpha.
func sample(sword *image.NRGBA, x, y float64, top int, cell [2]int) color.NRGBA {
	x0, y0 := math.Floor(x-0.5), math.Floor(y-0.5)
	fx, fy := x-0.5-x0, y-0.5-y0
	var r, g, b, a float64
	for _, corner := range [4][3]float64{
		{0, 0, (1 - fx) * (1 - fy)}, {1, 0, fx * (1 - fy)}, {0, 1, (1 - fx) * fy}, {1, 1, fx * fy},
	} {
		px, py := int(x0+corner[0]), int(y0+corner[1])
		if px < 0 || py < 0 || px >= cell[0] || py >= cell[1] {
			continue
		}
		pixel := sword.NRGBAAt(px, top+py)
		weight := corner[2] * float64(pixel.A)
		r += weight * float64(pixel.R)
		g += weight * float64(pixel.G)
		b += weight * float64(pixel.B)
		a += weight
	}
	if a == 0 {
		return color.NRGBA{}
	}
	return color.NRGBA{
		R: uint8(math.Round(r / a)), G: uint8(math.Round(g / a)), B: uint8(math.Round(b / a)),
		A: uint8(math.Round(a)),
	}
}

// over puts the rows [from, to) of a cell of `layer` over the same cell of `out`.
func over(out *image.NRGBA, layer image.Image, cell image.Rectangle, from, to int) {
	bounds := layer.Bounds()
	for y := from; y < to; y++ {
		for x := 0; x < cell.Dx(); x++ {
			pixel := layer.At(bounds.Min.X+x, bounds.Min.Y+y)
			source := color.NRGBAModel.Convert(pixel).(color.NRGBA)
			if source.A == 0 {
				continue
			}
			at := image.Pt(cell.Min.X+x, cell.Min.Y+y)
			out.SetNRGBA(at.X, at.Y, blend(out.NRGBAAt(at.X, at.Y), source))
		}
	}
}

// blend is the source over the destination.
func blend(destination, source color.NRGBA) color.NRGBA {
	sa, da := float64(source.A)/255, float64(destination.A)/255
	alpha := sa + da*(1-sa)
	if alpha == 0 {
		return color.NRGBA{}
	}
	mix := func(s, d uint8) uint8 {
		return uint8(math.Round((float64(s)*sa + float64(d)*da*(1-sa)) / alpha))
	}
	return color.NRGBA{
		R: mix(source.R, destination.R), G: mix(source.G, destination.G),
		B: mix(source.B, destination.B), A: uint8(math.Round(alpha * 255)),
	}
}

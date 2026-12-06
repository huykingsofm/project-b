// Package pack makes the atlas of one form of a character from the sheets of an animation
// folder: the file animations.json and the pages it names, each page being the rows of some
// directions and the frames of one clip side by side. The atlas has a row for each of the sixteen
// facings of the server (0 is east, then clockwise on the screen), and the clips side by side in
// each row, with the cells cut by half.
package pack

import (
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
)

// Facings is how many directions a character faces, the rows of the atlas.
const Facings = 16

// directionNamesByFacing names, for each facing of the server, the direction of the sheets.
var directionNamesByFacing = [Facings]string{
	"e", "ese", "se", "sse", "s", "ssw", "sw", "wsw",
	"w", "wnw", "nw", "nnw", "n", "nne", "ne", "ene",
}

// clipNamesInOrder are the clips of the atlas, from the column 0 of its rows, each of Frames cells.
var clipNamesInOrder = []string{"idle", "walk", "run"}

// Frames is how many cells a clip has in a row of the atlas.
const Frames = 8

// Animations is the file animations.json of a folder of sheets.
type Animations struct {
	FrameSize    [2]int            `json:"frameSize"`
	AnchorPixels [2]int            `json:"anchorPixels"`
	Directions   []string          `json:"directions"`
	Clips        map[string]ClipOf `json:"clips"`
}

// ClipOf is a clip of animations.json: the pages that hold it.
type ClipOf struct {
	FramesPerSecond int    `json:"fps"`
	Frames          int    `json:"frames"`
	Pages           []Page `json:"pages"`
}

// Page is a picture of a clip: the directions of its rows from the top.
type Page struct {
	Image string   `json:"image"`
	Rows  []string `json:"rows"`
}

// Atlas is the picture made, and what the art file says of it.
type Atlas struct {
	Image    *image.NRGBA
	Cell     int
	Columns  int
	Baseline int
	// Top is the line of the highest pixel that any cell draws, counted from the top of the cell:
	// the character is drawn from the baseline up to it.
	Top int
	// ClipColumns is the first column of each clip and ClipFPS how fast it plays.
	ClipColumns map[string]int
	ClipFPS     map[string]int
}

// ReadAnimations reads the file animations.json of a folder.
func ReadAnimations(folder string) (Animations, error) {
	var animations Animations
	data, err := os.ReadFile(filepath.Join(folder, "animations.json"))
	if err != nil {
		return animations, err
	}
	if err := json.Unmarshal(data, &animations); err != nil {
		return animations, fmt.Errorf("%s: %w", filepath.Join(folder, "animations.json"), err)
	}
	return animations, nil
}

// Make cuts the pages of the folder into the atlas. The frame is cut by half, so its side must be
// even; the foot of the anchor is the baseline.
func Make(folder string) (Atlas, error) {
	animations, err := ReadAnimations(folder)
	if err != nil {
		return Atlas{}, err
	}
	width, height := animations.FrameSize[0], animations.FrameSize[1]
	if width != height || width%2 != 0 || width <= 0 {
		return Atlas{}, fmt.Errorf(
			"the frame is %dx%d, want a square of an even side", width, height)
	}
	cell := width / 2
	atlas := Atlas{
		Image: image.NewNRGBA(
			image.Rect(0, 0, cell*Frames*len(clipNamesInOrder), cell*Facings)),
		Cell:        cell,
		Columns:     Frames * len(clipNamesInOrder),
		Baseline:    animations.AnchorPixels[1] / 2,
		ClipColumns: map[string]int{},
		ClipFPS:     map[string]int{},
	}
	rowByDirection := map[string]int{}
	for facing, name := range directionNamesByFacing {
		rowByDirection[name] = facing
	}
	for clipIndex, name := range clipNamesInOrder {
		clip, ok := animations.Clips[name]
		if !ok {
			return Atlas{}, fmt.Errorf("the folder has no clip %s", name)
		}
		if clip.Frames != Frames {
			return Atlas{}, fmt.Errorf(
				"the clip %s has %d frames, want %d", name, clip.Frames, Frames)
		}
		atlas.ClipColumns[name] = clipIndex * Frames
		atlas.ClipFPS[name] = clip.FramesPerSecond
		seen := 0
		for _, page := range clip.Pages {
			sheet, err := readPicture(filepath.Join(folder, page.Image))
			if err != nil {
				return Atlas{}, err
			}
			size := sheet.Bounds()
			if size.Dx() != width*clip.Frames || size.Dy() != height*len(page.Rows) {
				return Atlas{}, fmt.Errorf("%s is %v, want %dx%d", page.Image, size.Size(),
					width*clip.Frames, height*len(page.Rows))
			}
			for pageRow, direction := range page.Rows {
				facing, ok := rowByDirection[direction]
				if !ok {
					return Atlas{}, fmt.Errorf(
						"%s: the direction %q is not one of the sixteen", page.Image, direction)
				}
				halve(atlas.Image, sheet, pageRow*height, facing*cell, clipIndex*Frames*cell, cell)
				seen++
			}
		}
		if seen != Facings {
			return Atlas{}, fmt.Errorf(
				"the clip %s has %d directions, want %d", name, seen, Facings)
		}
	}
	atlas.Top = topOf(atlas.Image, cell)
	return atlas, nil
}

// topOf is the line, in a cell, of the highest pixel that is not clear in any cell of the picture.
func topOf(picture *image.NRGBA, cell int) int {
	top := cell
	for y := 0; y < picture.Bounds().Dy(); y++ {
		if y%cell >= top {
			continue
		}
		for x := 0; x < picture.Bounds().Dx(); x++ {
			if picture.NRGBAAt(x, y).A != 0 {
				top = y % cell
				break
			}
		}
	}
	return top
}

// halve draws a row of Frames cells of the sheet, from the line fromY, into the atlas, each cut
// by half by the mean of the four pixels that make one, the colors weighted by their alpha.
func halve(into *image.NRGBA, sheet *image.NRGBA, fromY, toY, toX, cell int) {
	for y := range cell {
		for x := 0; x < cell*Frames; x++ {
			var red, green, blue, alpha int
			for dy := range 2 {
				for dx := range 2 {
					pixel := sheet.NRGBAAt(2*x+dx, fromY+2*y+dy)
					weight := int(pixel.A)
					red += int(pixel.R) * weight
					green += int(pixel.G) * weight
					blue += int(pixel.B) * weight
					alpha += weight
				}
			}
			if alpha == 0 {
				continue
			}
			into.SetNRGBA(toX+x, toY+y, colorOf(red/alpha, green/alpha, blue/alpha, alpha/4))
		}
	}
}

func readPicture(path string) (*image.NRGBA, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	decoded, err := png.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	converted := image.NewNRGBA(decoded.Bounds())
	draw.Draw(converted, converted.Bounds(), decoded, decoded.Bounds().Min, draw.Src)
	return converted, nil
}

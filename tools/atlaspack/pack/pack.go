// Package pack makes the atlas of one form of a character from the rig that the designer hands
// over: a folder with a folder for each action, each with its manifest.json and the atlases that
// the manifest names. The atlas has a row for each of the sixteen facings of the server (0 is
// east, then clockwise on the screen), and the clips side by side in each row, each with the
// number of frames of its action, with the cells cut by half.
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

// directionNamesByFacing names, for each facing of the server, the direction of the manifests.
var directionNamesByFacing = [Facings]string{
	"e", "ese", "se", "sse", "s", "ssw", "sw", "wsw",
	"w", "wnw", "nw", "nnw", "n", "nne", "ne", "ene",
}

// Clips are the clips of the atlas, in the order of their columns, with the action of the rig that
// each is made from.
var Clips = []Clip{
	{Name: "idle", Action: "stand"},
	{Name: "walk", Action: "walk"},
	{Name: "run", Action: "run"},
	{Name: "hurt", Action: "hurt"},
}

// Clip is a clip of the atlas and the action of the rig that it is made from.
type Clip struct {
	Name   string
	Action string
}

// Manifest is the file manifest.json of an action.
type Manifest struct {
	Cell       [2]int                 `json:"cell"`
	Anchor     [2]int                 `json:"anchor"`
	DurationMs float64                `json:"durationMs"`
	Loop       bool                   `json:"loop"`
	Directions map[string][]FrameInfo `json:"directions"`
}

// FrameInfo is a frame of a direction: the atlas that holds it and its rectangle in it.
type FrameInfo struct {
	Atlas string `json:"atlas"`
	Rect  [4]int `json:"rect"`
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
	// ClipColumns is the first column of each clip, ClipFrames how many frames it has, ClipFPS how
	// fast it plays and ClipLoop whether it goes round.
	ClipColumns map[string]int
	ClipFrames  map[string]int
	ClipFPS     map[string]float64
	ClipLoop    map[string]bool
}

// ReadManifest reads the manifest of an action of the rig.
func ReadManifest(folder, action string) (Manifest, error) {
	var manifest Manifest
	path := filepath.Join(folder, action, "manifest.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return manifest, err
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return manifest, fmt.Errorf("%s: %w", path, err)
	}
	return manifest, nil
}

// Make cuts the atlases of the rig into one atlas. The frame is cut by half, so its side must be
// even; the foot of the anchor is the baseline, and it is the same in every action.
func Make(folder string) (Atlas, error) {
	manifests := make([]Manifest, len(Clips))
	columns := 0
	for index, clip := range Clips {
		manifest, err := ReadManifest(folder, clip.Action)
		if err != nil {
			return Atlas{}, err
		}
		manifests[index] = manifest
		frames := len(manifest.Directions["s"])
		if frames < 1 {
			return Atlas{}, fmt.Errorf(
				"the action %s has no frames in the direction s", clip.Action)
		}
		columns += frames
	}
	first := manifests[0]
	width := first.Cell[0]
	if first.Cell[1] != width || width%2 != 0 || width <= 0 {
		return Atlas{}, fmt.Errorf("the cell is %dx%d, want a square of an even side",
			first.Cell[0], first.Cell[1])
	}
	cell := width / 2
	atlas := Atlas{
		Image:       image.NewNRGBA(image.Rect(0, 0, cell*columns, cell*Facings)),
		Cell:        cell,
		Columns:     columns,
		Baseline:    first.Anchor[1] / 2,
		ClipColumns: map[string]int{},
		ClipFrames:  map[string]int{},
		ClipFPS:     map[string]float64{},
		ClipLoop:    map[string]bool{},
	}
	rowByDirection := map[string]int{}
	for facing, name := range directionNamesByFacing {
		rowByDirection[name] = facing
	}
	column := 0
	for index, clip := range Clips {
		manifest := manifests[index]
		if manifest.Cell != first.Cell || manifest.Anchor != first.Anchor {
			return Atlas{}, fmt.Errorf("the action %s has another cell or anchor than %s",
				clip.Action, Clips[0].Action)
		}
		frames := len(manifest.Directions["s"])
		if manifest.DurationMs <= 0 {
			return Atlas{}, fmt.Errorf(
				"the action %s lasts %v ms", clip.Action, manifest.DurationMs)
		}
		atlas.ClipColumns[clip.Name] = column
		atlas.ClipFrames[clip.Name] = frames
		atlas.ClipFPS[clip.Name] = float64(frames) * 1000 / manifest.DurationMs
		atlas.ClipLoop[clip.Name] = manifest.Loop
		pictures := map[string]*image.NRGBA{}
		if len(manifest.Directions) != Facings {
			return Atlas{}, fmt.Errorf("the action %s has %d directions, want %d",
				clip.Action, len(manifest.Directions), Facings)
		}
		for direction, listed := range manifest.Directions {
			facing, ok := rowByDirection[direction]
			if !ok {
				return Atlas{}, fmt.Errorf(
					"the action %s: the direction %q is not one of the sixteen",
					clip.Action, direction)
			}
			if len(listed) != frames {
				return Atlas{}, fmt.Errorf(
					"the action %s has %d frames in the direction %s, want %d",
					clip.Action, len(listed), direction, frames)
			}
			for frame, info := range listed {
				picture, ok := pictures[info.Atlas]
				if !ok {
					read, err := readPicture(filepath.Join(folder, clip.Action, info.Atlas))
					if err != nil {
						return Atlas{}, err
					}
					picture, pictures[info.Atlas] = read, read
				}
				rect := info.Rect
				size := picture.Bounds()
				if rect[2] != width || rect[3] != width || rect[0] < 0 || rect[1] < 0 ||
					rect[0]+rect[2] > size.Dx() || rect[1]+rect[3] > size.Dy() {
					return Atlas{}, fmt.Errorf(
						"%s/%s: the frame %d of %s is %v, outside the atlas %v",
						clip.Action, info.Atlas, frame, direction, rect, size.Size())
				}
				halve(atlas.Image, picture, rect[0], rect[1],
					(column+frame)*cell, facing*cell, cell)
			}
		}
		column += frames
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

// halve draws the frame of the sheet whose top left corner is (fromX, fromY) into the atlas at
// (toX, toY), cut by half by the mean of the four pixels that make one, the colors weighted by
// their alpha.
func halve(into *image.NRGBA, sheet *image.NRGBA, fromX, fromY, toX, toY, cell int) {
	for y := range cell {
		for x := range cell {
			var red, green, blue, alpha int
			for dy := range 2 {
				for dx := range 2 {
					pixel := sheet.NRGBAAt(fromX+2*x+dx, fromY+2*y+dy)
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

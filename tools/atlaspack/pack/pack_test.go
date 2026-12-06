package pack_test

import (
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/huykingsofm/project-b/tools/atlaspack/pack"
)

// sheetDirections is the order of the directions in the sheets of the animation folders.
var sheetDirections = []string{
	"s", "sse", "se", "ese", "e", "ene", "ne", "nne",
	"n", "nnw", "nw", "wnw", "w", "wsw", "sw", "ssw",
}

// serverDirections is the direction of each facing of the server: 0 is east, clockwise.
var serverDirections = []string{
	"e", "ese", "se", "sse", "s", "ssw", "sw", "wsw",
	"w", "wnw", "nw", "nnw", "n", "nne", "ne", "ene",
}

// aFolder writes a folder of sheets whose frames are 4 pixels wide, each pixel of a frame
// having the red of the index of its direction in the sheets and the green of its clip.
func aFolder(t *testing.T) string {
	folder := t.TempDir()
	type page struct {
		Image string   `json:"image"`
		Rows  []string `json:"rows"`
	}
	type clip struct {
		FPS    int    `json:"fps"`
		Frames int    `json:"frames"`
		Pages  []page `json:"pages"`
	}
	clips := map[string]clip{}
	for clipIndex, name := range []string{"idle", "walk", "run"} {
		made := clip{FPS: 6 + 4*clipIndex, Frames: pack.Frames}
		for first := 0; first < len(sheetDirections); first += 4 {
			rows := sheetDirections[first : first+4]
			picture := image.NewNRGBA(image.Rect(0, 0, 4*pack.Frames, 4*len(rows)))
			for row := range rows {
				for y := range 4 {
					for x := range 4 * pack.Frames {
						picture.SetNRGBA(x, 4*row+y, color.NRGBA{
							R: uint8(first + row + 1), G: uint8(clipIndex + 1),
							B: uint8(x/4 + 1), A: 255,
						})
					}
				}
			}
			file := name + "-" + string(rune('1'+first/4)) + ".png"
			written, err := os.Create(filepath.Join(folder, file))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(written, picture); err != nil {
				t.Fatal(err)
			}
			written.Close()
			made.Pages = append(made.Pages, page{Image: file, Rows: rows})
		}
		clips[name] = made
	}
	data, err := json.Marshal(map[string]any{
		"frameSize": []int{4, 4}, "anchorPixels": []int{2, 3}, "directions": sheetDirections,
		"clips": clips,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "animations.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	return folder
}

func TestTheAtlasHasARowForEachFacingOfTheServerAndTheClipsSideBySide(t *testing.T) {
	atlas, err := pack.Make(aFolder(t))
	if err != nil {
		t.Fatal(err)
	}
	if atlas.Cell != 2 || atlas.Columns != 24 || atlas.Baseline != 1 {
		t.Fatalf("the atlas has a cell of %d, %d columns and the baseline %d",
			atlas.Cell, atlas.Columns, atlas.Baseline)
	}
	for facing, name := range serverDirections {
		sheetIndex := -1
		for index, sheetName := range sheetDirections {
			if sheetName == name {
				sheetIndex = index
			}
		}
		for clipIndex, clip := range []string{"idle", "walk", "run"} {
			column := atlas.ClipColumns[clip]
			if column != clipIndex*pack.Frames {
				t.Fatalf("the clip %s starts at the column %d", clip, column)
			}
			for frame := range pack.Frames {
				pixel := atlas.Image.NRGBAAt((column+frame)*atlas.Cell, facing*atlas.Cell)
				if int(pixel.R) != sheetIndex+1 || int(pixel.G) != clipIndex+1 ||
					int(pixel.B) != frame+1 {
					t.Fatalf("the cell of the facing %d (%s), the clip %s, the frame %d is %v",
						facing, name, clip, frame, pixel)
				}
			}
		}
	}
}

func TestTheTopIsTheHighestLineOfACellThatIsNotClear(t *testing.T) {
	// every pixel of the frames is drawn, so the top is the first line
	atlas, err := pack.Make(aFolder(t))
	if err != nil {
		t.Fatal(err)
	}
	if atlas.Top != 0 {
		t.Fatalf("the top is %d, want 0", atlas.Top)
	}
}

func TestTheClipsKeepTheFramesPerSecondOfTheSheets(t *testing.T) {
	atlas, err := pack.Make(aFolder(t))
	if err != nil {
		t.Fatal(err)
	}
	if atlas.ClipFPS["idle"] != 6 || atlas.ClipFPS["walk"] != 10 || atlas.ClipFPS["run"] != 14 {
		t.Fatalf("the fps are %v", atlas.ClipFPS)
	}
}

func TestAFolderWithNoAnimationsIsRefused(t *testing.T) {
	if _, err := pack.Make(t.TempDir()); err == nil {
		t.Fatal("a folder with no animations.json was packed")
	}
}

func TestTheSheetsOfThePigsAreCutIntoTheAtlasThatTheArtFileTells(t *testing.T) {
	folder := filepath.Join("..", "..", "..", "clientdraft", "assets", "heo", "heo-con-hoat-anh")
	if _, err := os.Stat(folder); err != nil {
		t.Skip("the assets of the pigs are not here")
	}
	atlas, err := pack.Make(folder)
	if err != nil {
		t.Fatal(err)
	}
	if atlas.Top != 60 {
		t.Fatalf("the top of the piglet is %d, want 60", atlas.Top)
	}
	if atlas.Cell != 192 || atlas.Columns != 24 || atlas.Baseline != 180 ||
		atlas.Image.Bounds().Dx() != 192*24 || atlas.Image.Bounds().Dy() != 192*16 {
		t.Fatalf("the atlas is %v with a cell of %d and the baseline %d",
			atlas.Image.Bounds(), atlas.Cell, atlas.Baseline)
	}
}

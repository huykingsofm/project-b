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

// manifestDirections is the order of the directions in the manifests of the rig.
var manifestDirections = []string{
	"s", "sse", "se", "ese", "e", "ene", "ne", "nne",
	"n", "nnw", "nw", "wnw", "w", "wsw", "sw", "ssw",
}

// serverDirections is the direction of each facing of the server: 0 is east, clockwise.
var serverDirections = []string{
	"e", "ese", "se", "sse", "s", "ssw", "sw", "wsw",
	"w", "wnw", "nw", "nnw", "n", "nne", "ne", "ene",
}

// framesOfAction is how many frames each action of the test rig has, and durationOfAction how long
// each lasts, in milliseconds.
var (
	framesOfAction   = map[string]int{"stand": 3, "walk": 5, "run": 4, "hurt": 2}
	durationOfAction = map[string]float64{"stand": 600, "walk": 500, "run": 200, "hurt": 100}
)

// aRig writes a rig whose frames are 4 pixels wide: a folder for each action with one atlas that
// has a row for each direction, each pixel of a frame having the red of the index of its direction
// in the manifests, the green of its clip and the blue of its frame.
func aRig(t *testing.T) string {
	folder := t.TempDir()
	for clipIndex, clip := range pack.Clips {
		frames := framesOfAction[clip.Action]
		picture := image.NewNRGBA(image.Rect(0, 0, 4*frames, 4*len(manifestDirections)))
		directions := map[string][]map[string]any{}
		for row, direction := range manifestDirections {
			for frame := range frames {
				for y := range 4 {
					for x := range 4 {
						picture.SetNRGBA(4*frame+x, 4*row+y, color.NRGBA{
							R: uint8(row + 1), G: uint8(clipIndex + 1), B: uint8(frame + 1), A: 255,
						})
					}
				}
				directions[direction] = append(directions[direction], map[string]any{
					"atlas": "atlas-1.png", "rect": []int{4 * frame, 4 * row, 4, 4},
				})
			}
		}
		action := filepath.Join(folder, clip.Action)
		if err := os.MkdirAll(action, 0o755); err != nil {
			t.Fatal(err)
		}
		written, err := os.Create(filepath.Join(action, "atlas-1.png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(written, picture); err != nil {
			t.Fatal(err)
		}
		written.Close()
		data, err := json.Marshal(map[string]any{
			"cell": []int{4, 4}, "anchor": []int{2, 3}, "durationMs": durationOfAction[clip.Action],
			"loop": clip.Name != "hurt", "directions": directions,
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(action, "manifest.json"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return folder
}

func TestTheAtlasHasARowForEachFacingOfTheServerAndTheClipsSideBySide(t *testing.T) {
	atlas, err := pack.Make(aRig(t))
	if err != nil {
		t.Fatal(err)
	}
	if atlas.Cell != 2 || atlas.Columns != 14 || atlas.Baseline != 1 {
		t.Fatalf("the atlas has a cell of %d, %d columns and the baseline %d",
			atlas.Cell, atlas.Columns, atlas.Baseline)
	}
	for facing, name := range serverDirections {
		directionIndex := -1
		for index, listed := range manifestDirections {
			if listed == name {
				directionIndex = index
			}
		}
		column := 0
		for clipIndex, clip := range pack.Clips {
			if atlas.ClipColumns[clip.Name] != column {
				t.Fatalf("the clip %s starts at the column %d, want %d",
					clip.Name, atlas.ClipColumns[clip.Name], column)
			}
			frames := framesOfAction[clip.Action]
			if atlas.ClipFrames[clip.Name] != frames {
				t.Fatalf("the clip %s has %d frames, want %d",
					clip.Name, atlas.ClipFrames[clip.Name], frames)
			}
			for frame := range frames {
				pixel := atlas.Image.NRGBAAt((column+frame)*atlas.Cell, facing*atlas.Cell)
				if int(pixel.R) != directionIndex+1 || int(pixel.G) != clipIndex+1 ||
					int(pixel.B) != frame+1 {
					t.Fatalf("the cell of the facing %d (%s), the clip %s, the frame %d is %v",
						facing, name, clip.Name, frame, pixel)
				}
			}
			column += frames
		}
	}
}

func TestTheTopIsTheHighestLineOfACellThatIsNotClear(t *testing.T) {
	// every pixel of the frames is drawn, so the top is the first line
	atlas, err := pack.Make(aRig(t))
	if err != nil {
		t.Fatal(err)
	}
	if atlas.Top != 0 {
		t.Fatalf("the top is %d, want 0", atlas.Top)
	}
}

func TestTheClipsPlayAtTheSpeedAndLoopOfTheirManifest(t *testing.T) {
	atlas, err := pack.Make(aRig(t))
	if err != nil {
		t.Fatal(err)
	}
	// frames over the duration: 3 in 600 ms, 5 in 500 ms, 4 in 200 ms, 2 in 100 ms
	want := map[string]float64{"idle": 5, "walk": 10, "run": 20, "hurt": 20}
	for name, fps := range want {
		if atlas.ClipFPS[name] != fps {
			t.Fatalf("the clip %s plays at %v, want %v", name, atlas.ClipFPS[name], fps)
		}
	}
	if !atlas.ClipLoop["idle"] || !atlas.ClipLoop["run"] || atlas.ClipLoop["hurt"] {
		t.Fatalf("the clips loop as %v", atlas.ClipLoop)
	}
}

func TestARigWithNoActionIsRefused(t *testing.T) {
	if _, err := pack.Make(t.TempDir()); err == nil {
		t.Fatal("a folder with no actions was packed")
	}
}

func TestARigWhoseDirectionHasAnotherNumberOfFramesIsRefused(t *testing.T) {
	folder := aRig(t)
	path := filepath.Join(folder, "walk", "manifest.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]any
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	directions := manifest["directions"].(map[string]any)
	directions["n"] = directions["n"].([]any)[:2]
	data, err = json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := pack.Make(folder); err == nil {
		t.Fatal("a rig with a direction short of frames was packed")
	}
}

func TestTheRigsOfThePigsAreCutIntoTheAtlasThatTheArtFileTells(t *testing.T) {
	folder := filepath.Join(
		"..", "..", "..", "clientdraft", "assets", "heo", "heo-con-mau-05", "rig2d")
	if _, err := os.Stat(folder); err != nil {
		t.Skip("the assets of the pigs are not here")
	}
	atlas, err := pack.Make(folder)
	if err != nil {
		t.Fatal(err)
	}
	if atlas.Cell != 192 || atlas.Columns != 44 || atlas.Baseline != 180 ||
		atlas.Image.Bounds().Dx() != 192*44 || atlas.Image.Bounds().Dy() != 192*16 {
		t.Fatalf("the atlas is %v with a cell of %d and the baseline %d",
			atlas.Image.Bounds(), atlas.Cell, atlas.Baseline)
	}
}

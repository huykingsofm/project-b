// Package worldarttest makes the files of the looks of a world for the tests of the art: the
// manifest of a look and its atlases, as small as they can be.
package worldarttest

import (
	"encoding/json"
	"slices"

	"github.com/huykingsofm/project-b/tools/worldpush/worldart"
)

// Looks is the looks of the art file for the looks `look_1` and `look_2`, with the files that
// LookFiles makes.
const Looks = `[
		{"name": "look_1", "portrait": "ui/cursor", "weaponItem": "sword",
		 "manifest": "character/human/look_1/manifest.json"},
		{"name": "look_2", "portrait": "ui/cursor", "weaponItem": "sword",
		 "manifest": "character/human/look_2/manifest.json"}]`

// Cell is how wide and high a cell of the atlases of the looks is, in pixels.
const Cell = 10

// WeaponCell is how wide and high a cell of the atlas of the sword is, in pixels.
var WeaponCell = [2]int{4, 6}

// ActionFrames is how many frames each action of a look has.
const ActionFrames = 2

// WebP is the header of a WebP file of the extended form with the size.
func WebP(width, height int) string {
	header := make([]byte, 30)
	copy(header, "RIFF")
	copy(header[8:], "WEBPVP8X")
	header[24], header[25] = byte(width-1), byte((width-1)>>8)
	header[27], header[28] = byte(height-1), byte((height-1)>>8)
	return string(header)
}

// LookFiles is the manifest of a look, with a cell of 10 pixels, and the atlas of each of its
// actions and of its sword. The manifest names its pictures as the designer does, PNG files, and
// the world holds them as WebP.
func LookFiles(name string) map[string]string {
	files := map[string]string{}
	var directions []map[string]string
	for _, heading := range worldart.ActorHeadings {
		directions = append(directions, map[string]string{"id": heading})
	}
	actions := map[string]any{}
	for _, action := range worldart.ActorRequiredActions {
		files["character/human/"+name+"/short-hair/"+action+"/atlas-body.webp"] =
			WebP(ActionFrames*Cell, len(worldart.ActorHeadings)*Cell)
		headings := map[string]any{}
		for _, heading := range worldart.ActorHeadings {
			headings[heading] = map[string]any{"frames": []any{
				frame("behindBody", 1), frame("overBody", 2),
			}}
		}
		actions[action] = map[string]any{
			"loop": true, "returnTo": "stand", "durationsMs": []int{50, 70},
			"impactFrames": []int{1},
			"atlas":        map[string]string{"body": "short-hair/" + action + "/atlas-body.png"},
			"directions":   headings,
		}
		if slices.Contains(worldart.ActorGaits, action) {
			actions[action].(map[string]any)["distancePerCycle"] = 30
		}
	}
	files["character/human/"+name+"/short-hair/weapons/atlas-16.webp"] =
		WebP(worldart.ActorWeaponColumns*WeaponCell[0], 2*WeaponCell[1])
	manifest, _ := json.Marshal(map[string]any{
		"cell": []int{Cell, Cell}, "anchor": []int{5, 7}, "restHeight": 6, "directions": directions,
		"weapon": map[string]any{
			"id": "blade", "cell": WeaponCell[:], "atlas": "short-hair/weapons/atlas-16.png",
		},
		"actions": actions,
	})
	files["character/human/"+name+"/manifest.json"] = string(manifest)
	return files
}

func frame(layer string, scale float64) map[string]any {
	return map[string]any{"backWeapon": map[string]any{
		"layer": layer, "transform": []float64{scale, 0, 0, scale, 3.12345, 4},
	}}
}

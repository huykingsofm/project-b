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
		 "outfits": [{"fromMajorRealm": 0, "manifest": "character/human/look_1/manifest.json"}]},
		{"name": "look_2", "portrait": "ui/cursor", "weaponItem": "sword",
		 "outfits": [{"fromMajorRealm": 0, "manifest": "character/human/look_2/manifest.json"}]}]`

// Cell is how wide and high a cell of the atlases of the looks is, in pixels.
const Cell = 10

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

// LookFiles is the manifest of a look, with a cell of 10 pixels, and the two atlases of each of its
// actions, the body alone and the body holding the sword. The manifest names its pictures as the
// designer does, PNG files, and the world holds them as WebP.
func LookFiles(name string) map[string]string {
	files := map[string]string{}
	var directions []map[string]string
	for _, heading := range worldart.ActorHeadings {
		directions = append(directions, map[string]string{"id": heading})
	}
	actions := map[string]any{}
	for _, action := range worldart.ActorRequiredActions {
		for _, kind := range []string{"body", "equipped"} {
			files["character/human/"+name+"/"+action+"/atlas-"+kind+".webp"] =
				WebP(ActionFrames*Cell, len(worldart.ActorHeadings)*Cell)
		}
		actions[action] = map[string]any{
			"loop": true, "returnTo": "stand", "durationsMs": []int{50, 70},
			"impactFrames": []int{1},
			"atlas": map[string]string{
				"body": action + "/atlas-body.png", "equipped": action + "/atlas-equipped.png",
			},
		}
		if slices.Contains(worldart.ActorGaits, action) {
			actions[action].(map[string]any)["distancePerCycle"] = 30
		}
	}
	manifest, _ := json.Marshal(map[string]any{
		"cell": []int{Cell, Cell}, "anchor": []int{5, 7}, "restHeight": 6, "directions": directions,
		"actions": actions,
	})
	files["character/human/"+name+"/manifest.json"] = string(manifest)
	return files
}

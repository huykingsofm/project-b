// Package worldarttest makes the files of the looks of a world for the tests of the art: the
// manifest of a look and its atlases, as small as they can be.
package worldarttest

import (
	"encoding/json"
	"slices"

	"github.com/huykingsofm/project-b/tools/worldpush/worldart"
)

// SixPortraits is the portraits of a look in the art file: one for each tier, all of them
// `ui/cursor`.
const SixPortraits = `["ui/cursor", "ui/cursor", "ui/cursor", "ui/cursor", ` +
	`"ui/cursor", "ui/cursor"]`

// Looks is the looks of the art file for the looks `look_1` and `look_2`, with the files that
// LookFiles makes.
const Looks = `[
		{"name": "look_1", "portraits": ` + SixPortraits + `,
		 "manifest": "character/human/look_1/manifest.json"},
		{"name": "look_2", "portraits": ` + SixPortraits + `,
		 "manifest": "character/human/look_2/manifest.json"}]`

// clip is a clip of two frames in the row, with the sockets of the sword when it has them.
func clip(row, frames int, sword bool) map[string]any {
	clip := map[string]any{
		"row": row, "column": 0, "frames": frames, "durationsMs": slices.Repeat([]int{50}, frames),
		"end": "stand",
	}
	if sword {
		socket := map[string]any{
			"grip": []float64{3, 4}, "rotationDeg": -15, "flipX": true, "layer": "inFrontOfBody",
		}
		clip["weaponSockets"] = slices.Repeat([]any{socket}, frames)
	}
	return clip
}

// WebP is the header of a WebP file of the extended form with the size.
func WebP(width, height int) string {
	header := make([]byte, 30)
	copy(header, "RIFF")
	copy(header[8:], "WEBPVP8X")
	header[24], header[25] = byte(width-1), byte((width-1)>>8)
	header[27], header[28] = byte(height-1), byte((height-1)>>8)
	return string(header)
}

// LookFiles is the manifest of a look, with a cell of 10 pixels, and each of its atlases.
func LookFiles(name string) map[string]string {
	files := map[string]string{}
	realms := map[string]any{}
	for _, tier := range worldart.ActorTiers {
		headings := map[string]any{}
		for _, heading := range worldart.ActorHeadings {
			atlas := "atlas/" + tier + "/" + heading + ".webp"
			files["character/human/"+name+"/"+atlas] = WebP(30, 80)
			clips := map[string]any{}
			for index, name := range []string{
				"walk", "run", "attack", "hurt", "corpse", "stand", "charge", "combo",
			} {
				sword := name == "attack" || name == "charge" || name == "combo"
				clips[name] = clip(index, 2, sword)
			}
			clips["armedStand"] = clip(5, 1, true)
			headings[heading] = map[string]any{"atlas": atlas, "clips": clips}
		}
		realms[tier] = headings
	}
	manifest, _ := json.Marshal(map[string]any{
		"cell": []int{10, 10}, "anchor": []int{5, 7}, "displayScale": 0.5, "realms": realms,
		"weapon": map[string]any{
			"id": "sword", "sourceGrip": []int{2, 3}, "uniformScale": 0.5,
			"frontHandMask": map[string]any{"radius": 4, "feather": 0.5},
			"attachedClips": []string{"attack", "armedStand", "charge", "combo"},
		},
	})
	files["character/human/"+name+"/manifest.json"] = string(manifest)
	return files
}

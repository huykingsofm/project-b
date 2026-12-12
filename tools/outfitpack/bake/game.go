package bake

import (
	"fmt"
	"slices"

	"github.com/huykingsofm/project-b/tools/worldpush/worldart"
)

// headingNames are the names that the handover gives the headings, by the name of the game.
var headingNames = map[string]string{
	"e": "east", "ese": "ese", "se": "southeast", "sse": "sse", "s": "south", "ssw": "ssw",
	"sw": "southwest", "wsw": "wsw", "w": "west", "wnw": "wnw", "nw": "northwest", "nnw": "nnw",
	"n": "north", "nne": "nne", "ne": "northeast", "ene": "ene",
}

// impactFramesOf are the frames at which an action that the handover gives no impact frame has its
// blow, as the other looks have them: the hit is felt at once, and the fall touches the ground.
var impactFramesOf = map[string][]int{"hurt": {0}, "fall": {4}}

// returningActions are the actions that go back to `stand` when they end.
var returningActions = []string{"punch-down", "punch-forward", "hurt"}

// GameManifest is the manifest that the game reads (the art file of the world names it), from the
// handover and how large the outfit is drawn. Its atlases are named as PNG files, the world holds
// them as WebP files.
func GameManifest(handover Handover, scale float64) (map[string]any, error) {
	headings := make([]map[string]string, len(worldart.ActorHeadings))
	for _, direction := range handover.Directions {
		name, known := headingNames[direction.ID]
		if !known || direction.Row < 0 || direction.Row >= len(headings) ||
			worldart.ActorHeadings[direction.Row] != name {
			return nil, fmt.Errorf("the heading %q is not in the row %d of the facings of the game",
				direction.ID, direction.Row)
		}
		headings[direction.Row] = map[string]string{"id": name}
	}
	missing := func(heading map[string]string) bool { return heading == nil }
	if slices.ContainsFunc(headings, missing) {
		return nil, fmt.Errorf("the handover does not have the sixteen headings")
	}
	actions := map[string]any{}
	for _, name := range worldart.ActorRequiredActions {
		action, found := handover.Actions[name]
		if !found {
			return nil, fmt.Errorf("the handover has no action %q", name)
		}
		entry := map[string]any{
			"durationsMs": action.DurationsMs, "loop": action.Loop,
			"atlas": map[string]string{
				"body": name + "/atlas-body.png", "equipped": name + "/atlas-equipped.png",
			},
		}
		if slices.Contains(returningActions, name) {
			entry["returnTo"] = "stand"
		}
		if action.HoldLastFrame {
			entry["holdLastFrame"] = true
		}
		if action.DistancePerCycle > 0 {
			entry["distancePerCycle"] = action.DistancePerCycle
		}
		switch {
		case action.ImpactFrame != nil:
			entry["impactFrames"] = []int{*action.ImpactFrame}
		case impactFramesOf[name] != nil:
			entry["impactFrames"] = impactFramesOf[name]
		}
		actions[name] = entry
	}
	return map[string]any{
		"cell": handover.Cell, "anchor": handover.Anchor, "restHeight": handover.StandingHeight,
		"scale": scale, "directions": headings, "actions": actions,
	}, nil
}

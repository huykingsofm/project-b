// Package worldfiletest writes the files of a world for tests.
package worldfiletest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/huykingsofm/project-b/server/game/worldfile"
)

// Write writes the files of a world to a directory and returns the path of its world file: the
// world file with the config of the world file at configFrom, the zones and the tunnels, and the
// files that it points to, given by name and content and counted from its cwd. The world file
// points to "entities.json", and to "art.json" and "audio.json" when the files have them. The entry
// named "spawners" is not a file: it is the list of spawners of the world file (none when it is
// left out).
func Write(
	t testing.TB, configFrom string, zones string, tunnels string, files map[string]string,
) string {
	t.Helper()
	from, err := worldfile.Load(configFrom)
	if err != nil {
		t.Fatal(err)
	}
	config, err := json.Marshal(from.Config)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	spawners, hasSpawners := files["spawners"]
	if !hasSpawners {
		spawners = `[]`
	}
	art := ""
	if _, hasArt := files["art.json"]; hasArt {
		art = `"art": "art.json",`
	}
	audio := ""
	if _, hasAudio := files["audio.json"]; hasAudio {
		audio = `"audio": "audio.json",`
	}
	world := `{"cwd": "files", "config": ` + string(config) + `, "tickMs": 50,
		"entities": "entities.json", ` + art + audio + ` "zones": ` + zones + `,
		"tunnels": ` + tunnels + `, "spawners": ` + spawners + `}`
	for name, content := range files {
		if name == "spawners" {
			continue
		}
		path := filepath.Join(dir, "files", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	worldPath := filepath.Join(dir, "world.json")
	if err := os.WriteFile(worldPath, []byte(world), 0o600); err != nil {
		t.Fatal(err)
	}
	return worldPath
}
